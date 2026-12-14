package main

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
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

type draft struct {
	Name, Category, Description, Price string
}

type page struct {
	Title, Section, Notice, Error string
	Products                      []product
	Cart                          []cartLine
	Total                         int64
	Draft                         draft
	Order                         receipt
	Stats                         statistics
}

func routes(db *sql.DB) (http.Handler, error) {
	view, err := template.New("shop.html").Funcs(template.FuncMap{"money": money}).
		ParseFS(files, "templates/shop.html")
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
	mux.HandleFunc("GET /{$}", a.catalog)
	mux.HandleFunc("GET /manage", a.manage)
	mux.HandleFunc("POST /products", a.createProduct)
	mux.HandleFunc("POST /products/{id}/delete", a.deleteProduct)
	mux.HandleFunc("GET /cart", a.showCart)
	mux.HandleFunc("POST /cart/{id}/add", a.addToCart)
	mux.HandleFunc("POST /cart/{id}/remove", a.deleteFromCart)
	mux.HandleFunc("POST /checkout", a.pay)
	mux.HandleFunc("GET /orders/{id}", a.order)
	mux.HandleFunc("GET /analytics", a.analytics)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Некоректні дані форми.", http.StatusBadRequest)
				return
			}
		}
		mux.ServeHTTP(w, r)
	}), nil
}

func money(price int64) string {
	digits := strconv.FormatInt(price/100, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "\u202f" + digits[i:]
	}
	return fmt.Sprintf("%s,%02d\u00a0₴", digits, price%100)
}

func cents(text string) (int64, error) {
	major, minor, hasFraction := strings.Cut(strings.ReplaceAll(text, ",", "."), ".")
	whole, err := strconv.ParseUint(major, 10, 32)
	if err != nil || whole > 999999 {
		return 0, fmt.Errorf("Введіть ціну від 0,01 до 999 999,99 грн.")
	}
	var fraction uint64
	if hasFraction {
		if len(minor) == 1 {
			minor += "0"
		}
		fraction, err = strconv.ParseUint(minor, 10, 8)
		if len(minor) != 2 || err != nil {
			return 0, fmt.Errorf("Ціна має містити не більше двох знаків після коми.")
		}
	}
	price := int64(whole*100 + fraction)
	if price == 0 {
		return 0, fmt.Errorf("Ціна має бути більшою за нуль.")
	}
	return price, nil
}

func (a *app) render(w http.ResponseWriter, status int, data page) {
	var html bytes.Buffer
	if err := a.view.Execute(&html, data); err != nil {
		failed(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	html.WriteTo(w)
}

func failed(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Запис не знайдено.", http.StatusNotFound)
		return
	}
	log.Print(err)
	http.Error(w, "Не вдалося виконати операцію.", http.StatusInternalServerError)
}

func readID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return 0, false
	}
	return id, true
}

func session(w http.ResponseWriter, r *http.Request) (string, error) {
	const cookieName = "arkush_customer"
	if cookie, err := r.Cookie(cookieName); err == nil && len(cookie.Value) == 32 {
		if _, err := hex.DecodeString(cookie.Value); err == nil {
			return cookie.Value, nil
		}
	}
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	key := hex.EncodeToString(token[:])
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: key, Path: "/", MaxAge: 86400 * 30,
		HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
	return key, nil
}

func (a *app) catalog(w http.ResponseWriter, r *http.Request) {
	list, err := products(r.Context(), a.db)
	if err != nil {
		failed(w, err)
		return
	}
	a.render(w, 200, page{Title: "Каталог", Section: "catalog", Products: list})
}

func (a *app) manage(w http.ResponseWriter, r *http.Request) {
	a.showManagement(w, r, draft{}, "")
}

func (a *app) showManagement(w http.ResponseWriter, r *http.Request, form draft, message string) {
	list, err := products(r.Context(), a.db)
	if err != nil {
		failed(w, err)
		return
	}
	view := page{Title: "Товари", Section: "manage", Products: list, Draft: form, Error: message}
	switch r.URL.Query().Get("status") {
	case "created":
		view.Notice = "Товар додано до каталогу."
	case "deleted":
		view.Notice = "Товар видалено з каталогу."
	}
	status := http.StatusOK
	if message != "" {
		status = http.StatusUnprocessableEntity
	}
	a.render(w, status, view)
}

func (a *app) createProduct(w http.ResponseWriter, r *http.Request) {
	field := func(name string) string { return strings.TrimSpace(r.PostForm.Get(name)) }
	form := draft{field("name"), field("category"), field("description"), field("price")}
	price, err := cents(form.Price)
	if err != nil {
		a.showManagement(w, r, form, err.Error())
		return
	}
	if form.Name == "" || form.Category == "" || form.Description == "" ||
		utf8.RuneCountInString(form.Name) > 80 || utf8.RuneCountInString(form.Category) > 48 ||
		utf8.RuneCountInString(form.Description) > 220 {
		a.showManagement(w, r, form, "Заповніть назву, розділ і опис у межах указаних розмірів.")
		return
	}
	if err := addProduct(r.Context(), a.db, product{
		Name: form.Name, Category: form.Category, Description: form.Description, Price: price,
	}); err != nil {
		failed(w, err)
		return
	}
	http.Redirect(w, r, "/manage?status=created", http.StatusSeeOther)
}

func (a *app) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, valid := readID(w, r)
	if !valid {
		return
	}
	if err := removeProduct(r.Context(), a.db, id); err != nil {
		failed(w, err)
		return
	}
	http.Redirect(w, r, "/manage?status=deleted", http.StatusSeeOther)
}

func (a *app) showCart(w http.ResponseWriter, r *http.Request) {
	key, err := session(w, r)
	if err != nil {
		failed(w, err)
		return
	}
	lines, err := cartItems(r.Context(), a.db, key)
	if err != nil {
		failed(w, err)
		return
	}
	view := page{Title: "Кошик", Section: "cart", Cart: lines, Total: cartTotal(lines)}
	switch r.URL.Query().Get("status") {
	case "added":
		view.Notice = "Товар додано в кошик."
	case "removed":
		view.Notice = "Позицію видалено з кошика."
	case "empty":
		view.Error = errEmptyCart.Error()
	case "unavailable":
		view.Error = errUnavailable.Error()
	}
	a.render(w, 200, view)
}

func (a *app) addToCart(w http.ResponseWriter, r *http.Request) {
	id, valid := readID(w, r)
	if !valid {
		return
	}
	q, err := strconv.ParseInt(r.PostForm.Get("quantity"), 10, 64)
	if err != nil || q < 1 || q > 99 {
		http.Error(w, "Кількість має бути від 1 до 99.", http.StatusBadRequest)
		return
	}
	key, err := session(w, r)
	if err != nil {
		failed(w, err)
		return
	}
	err = putInCart(r.Context(), a.db, key, id, q)
	if errors.Is(err, errUnavailable) {
		http.Redirect(w, r, "/cart?status=unavailable", http.StatusSeeOther)
		return
	}
	if err != nil {
		failed(w, err)
		return
	}
	http.Redirect(w, r, "/cart?status=added", http.StatusSeeOther)
}

func (a *app) deleteFromCart(w http.ResponseWriter, r *http.Request) {
	id, valid := readID(w, r)
	if !valid {
		return
	}
	key, err := session(w, r)
	if err != nil {
		failed(w, err)
		return
	}
	if _, err := a.db.ExecContext(r.Context(),
		"DELETE FROM cart WHERE session = ? AND product_id = ?", key, id); err != nil {
		failed(w, err)
		return
	}
	http.Redirect(w, r, "/cart?status=removed", http.StatusSeeOther)
}

func (a *app) pay(w http.ResponseWriter, r *http.Request) {
	key, err := session(w, r)
	if err != nil {
		failed(w, err)
		return
	}
	id, err := checkout(r.Context(), a.db, key, time.Now().UTC().Format(time.DateOnly))
	if errors.Is(err, errEmptyCart) {
		http.Redirect(w, r, "/cart?status=empty", http.StatusSeeOther)
		return
	}
	if err != nil {
		failed(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/orders/%d", id), http.StatusSeeOther)
}

func (a *app) order(w http.ResponseWriter, r *http.Request) {
	id, valid := readID(w, r)
	if !valid {
		return
	}
	key, err := session(w, r)
	if err != nil {
		failed(w, err)
		return
	}
	order, err := findReceipt(r.Context(), a.db, key, id)
	if err != nil {
		failed(w, err)
		return
	}
	a.render(w, 200, page{Title: "Замовлення", Section: "receipt", Order: order})
}

func (a *app) analytics(w http.ResponseWriter, r *http.Request) {
	orders, err := purchaseHistory(r.Context(), a.db)
	if err != nil {
		failed(w, err)
		return
	}
	a.render(w, 200, page{Title: "Аналітика продажів", Section: "analytics", Stats: summarize(orders)})
}
