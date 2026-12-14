package main

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"time"
)

var demoProducts = []product{
	{Name: "Блокнот A5", Category: "Нотатки", Price: 12900, Description: "Крапкова розмітка, 80 аркушів, щільна обкладинка."},
	{Name: "Гелева ручка 0,5 мм", Category: "Письмо", Price: 5400, Description: "Чорне чорнило та тонка лінія для конспектів."},
	{Name: "Набір маркерів", Category: "Письмо", Price: 17900, Description: "Шість пастельних кольорів для виділення тексту."},
	{Name: "Тижневий планер", Category: "Планування", Price: 14900, Description: "Недатовані сторінки для пріоритетів і списків справ."},
	{Name: "Самоклейні закладки", Category: "Нотатки", Price: 6500, Description: "П’ять кольорів для швидкої навігації в книжці."},
	{Name: "Настільний органайзер", Category: "Організація", Price: 21900, Description: "Відділення для ручок, карток і дрібниць."},
	{Name: "Папка на гумці A4", Category: "Організація", Price: 9900, Description: "Щільний картон для документів і роздруківок."},
	{Name: "Набір олівців HB", Category: "Письмо", Price: 11900, Description: "Шість графітних олівців для креслень та ескізів."},
}

func seedDemo(ctx context.Context, db *sql.DB, today time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var occupied bool
	query := "SELECT EXISTS(SELECT 1 FROM products UNION ALL SELECT 1 FROM orders)"
	if err := tx.QueryRowContext(ctx, query).Scan(&occupied); err != nil {
		return err
	}
	if occupied {
		return nil
	}

	products := append([]product(nil), demoProducts...)
	for i := range products {
		p := &products[i]
		result, err := tx.ExecContext(ctx, `INSERT INTO products
			(name, category, description, price) VALUES (?, ?, ?, ?)`,
			p.Name, p.Category, p.Description, p.Price)
		if err != nil {
			return err
		}
		p.ID, err = result.LastInsertId()
		if err != nil {
			return err
		}
	}

	dailyOrders := []int{7, 11, 8, 12, 9, 15, 12, 10, 8, 13, 9, 12, 11, 13}
	patterns := [][]int{{0, 1}, {0, 1}, {0, 1, 2}, {0, 3}, {1, 4}, {0, 2},
		{0, 1}, {5, 6}, {0, 6}, {7, 4}, {0}, {2}, {0, 4}, {1, 3}, {6, 3, 7}, {2, 5}}
	random := rand.New(rand.NewSource(42))
	for i, count := range dailyOrders {
		day := today.AddDate(0, 0, i-len(dailyOrders)+1).Format(time.DateOnly)
		buyers := count - (i%4 + 1)
		for j := 0; j < count; j++ {
			customer := fmt.Sprintf("demo-%02d", j%buyers)
			pattern := patterns[random.Intn(len(patterns))]
			var items []cartLine
			for _, index := range pattern {
				p := products[index]
				items = append(items, cartLine{p.ID, p.Name, p.Price, int64(1 + random.Intn(3))})
			}
			if _, err := insertOrder(ctx, tx, customer, day, items); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
