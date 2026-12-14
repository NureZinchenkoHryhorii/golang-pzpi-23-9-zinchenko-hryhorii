package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type app struct {
	db   *sql.DB
	view *template.Template
}

type formField struct {
	field
	Value   string
	Options []option
}

type page struct {
	Kind, Title, Active, Action, Message, Error string
	Catalog                                     []resource
	Resource                                    *resource
	Records                                     []record
	Fields                                      []formField
	Analytics                                   analytics
}

func routes(db *sql.DB) (http.Handler, error) {
	view, err := template.New("page.html").
		Funcs(template.FuncMap{"money": money}).
		ParseFS(files, "templates/page.html")
	if err != nil {
		return nil, err
	}
	assets, err := fs.Sub(files, "static")
	if err != nil {
		return nil, err
	}

	a := &app{db: db, view: view}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("GET /{$}", a.dashboard)
	mux.HandleFunc("GET /records/{table}", a.list)
	mux.HandleFunc("GET /records/{table}/new", a.form)
	mux.HandleFunc("GET /records/{table}/{id}/edit", a.form)
	mux.HandleFunc("POST /records/{table}", a.save)
	mux.HandleFunc("POST /records/{table}/{id}", a.save)
	mux.HandleFunc("POST /records/{table}/{id}/delete", a.remove)
	return mux, nil
}

func money(amount int64) string {
	digits := strconv.FormatInt(amount, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "\u00a0" + digits[i:]
	}
	return digits + "\u00a0₴"
}

func (a *app) render(w http.ResponseWriter, status int, data page) {
	data.Catalog = catalog
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := a.view.Execute(w, data); err != nil {
		log.Print(err)
	}
}

func failed(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Запис не знайдено.", http.StatusNotFound)
		return
	}
	log.Print(err)
	http.Error(w, "Не вдалося виконати операцію.", http.StatusInternalServerError)
}

func routeResource(w http.ResponseWriter, r *http.Request) (*resource, int64) {
	res := findResource(r.PathValue("table"))
	id := int64(0)
	if raw := r.PathValue("id"); raw != "" {
		id, _ = strconv.ParseInt(raw, 10, 64)
		if id <= 0 {
			res = nil
		}
	}
	if res == nil {
		http.NotFound(w, r)
	}
	return res, id
}

func (a *app) dashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := readAnalytics(r.Context(), a.db)
	if err != nil {
		failed(w, err)
		return
	}
	a.render(w, 200, page{Kind: "dashboard", Title: "Аналітика", Active: "dashboard", Analytics: stats})
}

func (a *app) list(w http.ResponseWriter, r *http.Request) {
	res, _ := routeResource(w, r)
	if res == nil {
		return
	}
	rows, err := listRecords(r.Context(), a.db, res)
	if err != nil {
		failed(w, err)
		return
	}
	data := page{Kind: "list", Title: res.Title, Active: res.Key, Resource: res, Records: rows}
	switch r.URL.Query().Get("status") {
	case "created":
		data.Message = "Запис додано."
	case "updated":
		data.Message = "Зміни збережено."
	case "deleted":
		data.Message = "Запис видалено."
	case "linked":
		data.Error = "Запис пов’язаний з іншими даними. Спочатку змініть або видаліть залежні записи."
	}
	a.render(w, 200, data)
}

func (a *app) form(w http.ResponseWriter, r *http.Request) {
	res, id := routeResource(w, r)
	if res == nil {
		return
	}
	values := make([]string, len(res.Fields))
	if id != 0 {
		row, err := getRecord(r.Context(), a.db, res, id)
		if err != nil {
			failed(w, err)
			return
		}
		values = row.Values
	}
	a.showForm(w, r, res, id, values, "")
}

func (a *app) showForm(w http.ResponseWriter, r *http.Request, res *resource, id int64, values []string, message string) {
	data := page{Kind: "form", Title: "Додати " + res.Singular, Active: res.Key,
		Action: "/records/" + res.Key, Resource: res, Error: message}
	if id != 0 {
		data.Title = "Редагувати запис"
		data.Action += "/" + strconv.FormatInt(id, 10)
	}
	for i, field := range res.Fields {
		entry := formField{field: field, Value: values[i]}
		if field.Ref != nil {
			options, err := choices(r.Context(), a.db, field.Ref)
			if err != nil {
				failed(w, err)
				return
			}
			entry.Options = options
		}
		data.Fields = append(data.Fields, entry)
	}
	status := http.StatusOK
	if message != "" {
		status = http.StatusUnprocessableEntity
	}
	a.render(w, status, data)
}

func parseValues(res *resource, raw []string) (map[string]any, error) {
	values := make(map[string]any)
	for i, field := range res.Fields {
		s := raw[i]
		switch {
		case field.Ref != nil:
			id, err := strconv.ParseInt(s, 10, 64)
			if err != nil || id < 1 {
				return nil, inputError("Виберіть значення у полі «" + field.Label + "».")
			}
			values[field.Key] = id
		case field.Kind == "number":
			value, err := strconv.ParseInt(s, 10, 64)
			if err != nil || value < field.Min || value > field.Max {
				message := fmt.Sprintf("Поле «%s» має містити ціле число від %d до %d.",
					field.Label, field.Min, field.Max)
				return nil, inputError(message)
			}
			values[field.Key] = value
		case field.Kind == "date":
			date, err := time.Parse(time.DateOnly, s)
			if err != nil || date.Year() < 1 || date.Format(time.DateOnly) != s {
				return nil, inputError("Вкажіть коректну дату у полі «" + field.Label + "».")
			}
			values[field.Key] = s
		default:
			if s == "" || utf8.RuneCountInString(s) > 160 {
				return nil, inputError("Заповніть поле «" + field.Label + "» (до 160 символів).")
			}
			values[field.Key] = s
		}
	}
	return values, nil
}

func (a *app) save(w http.ResponseWriter, r *http.Request) {
	res, id := routeResource(w, r)
	if res == nil {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некоректні дані форми.", http.StatusBadRequest)
		return
	}
	raw := make([]string, len(res.Fields))
	for i, field := range res.Fields {
		raw[i] = strings.TrimSpace(r.PostForm.Get(field.Key))
	}
	values, err := parseValues(res, raw)
	if err == nil {
		err = saveRecord(r.Context(), a.db, res, id, values)
	}
	if err != nil {
		var input inputError
		switch {
		case errors.As(err, &input):
			a.showForm(w, r, res, id, raw, input.Error())
		case sqliteCode(err) == 2067:
			a.showForm(w, r, res, id, raw, "Запис із такою назвою або номером уже є.")
		case sqliteCode(err) == 787:
			a.showForm(w, r, res, id, raw, "Один із вибраних записів більше не існує.")
		default:
			failed(w, err)
		}
		return
	}
	status := "created"
	if id != 0 {
		status = "updated"
	}
	http.Redirect(w, r, "/records/"+res.Key+"?status="+status, http.StatusSeeOther)
}

func (a *app) remove(w http.ResponseWriter, r *http.Request) {
	res, id := routeResource(w, r)
	if res == nil {
		return
	}
	err := deleteRecord(r.Context(), a.db, res, id)
	status := "deleted"
	switch {
	case sqliteCode(err) == 787 || sqliteCode(err) == 1811:
		status = "linked"
	case err != nil:
		failed(w, err)
		return
	}
	http.Redirect(w, r, "/records/"+res.Key+"?status="+status, http.StatusSeeOther)
}
