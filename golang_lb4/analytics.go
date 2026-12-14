package main

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"strings"
	"time"
)

type purchase struct {
	Day, Customer string
	Total         int64
	Items         []cartLine
}

type dayStat struct {
	Date, Label          string
	Buyers, Orders       int
	BuyersBar, OrdersBar int
}

type frequency struct {
	Name  string
	Count int64
}

type statistics struct {
	Orders                   int
	Revenue, Mean, Median    int64
	Days                     []dayStat
	MinDays, MaxDays         string
	MinOrders, MaxOrders     int
	Best                     frequency
	Companions, Common, Rare []frequency
	DistinctBaskets          int
}

func purchaseHistory(ctx context.Context, db *sql.DB) ([]purchase, error) {
	const query = `SELECT o.id, o.day, o.customer, o.total, i.product_id, i.name, i.price, i.quantity
		FROM orders o JOIN order_items i ON i.order_id = o.id ORDER BY o.id, i.product_id`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []purchase
	var previous int64
	for rows.Next() {
		var id int64
		var order purchase
		var line cartLine
		if err := rows.Scan(&id, &order.Day, &order.Customer, &order.Total,
			&line.ID, &line.Name, &line.Price, &line.Quantity); err != nil {
			return nil, err
		}
		if id != previous {
			list = append(list, order)
			previous = id
		}
		last := &list[len(list)-1]
		last.Items = append(last.Items, line)
	}
	return list, rows.Err()
}

func summarize(orders []purchase) statistics {
	result := statistics{Orders: len(orders)}
	if len(orders) == 0 {
		return result
	}
	totals := make([]int64, 0, len(orders))
	units := map[int64]frequency{}
	for _, order := range orders {
		result.Revenue += order.Total
		totals = append(totals, order.Total)
		for _, line := range order.Items {
			stat := units[line.ID]
			stat.Name = line.Name
			stat.Count += line.Quantity
			units[line.ID] = stat
		}
	}

	slices.Sort(totals)
	n := len(totals)
	result.Mean = (result.Revenue + int64(n)/2) / int64(n)
	result.Median = totals[n/2]
	if n%2 == 0 {
		result.Median = (totals[n/2-1] + totals[n/2] + 1) / 2
	}
	byDay(&result, orders)
	purchasePatterns(&result, orders, units)
	return result
}

func byDay(result *statistics, orders []purchase) {
	purchases := map[string]int{}
	customers := map[string]map[string]bool{}
	first, last := orders[0].Day, orders[0].Day
	for _, order := range orders {
		day := order.Day
		first, last = min(first, day), max(last, day)
		purchases[day]++
		if customers[day] == nil {
			customers[day] = map[string]bool{}
		}
		customers[day][order.Customer] = true
		result.MaxOrders = max(result.MaxOrders, purchases[day])
	}
	result.MinOrders = result.MaxOrders
	cursor, _ := time.Parse(time.DateOnly, first)
	for ; cursor.Format(time.DateOnly) <= last; cursor = cursor.AddDate(0, 0, 1) {
		date := cursor.Format(time.DateOnly)
		orders, buyers := purchases[date], len(customers[date])
		result.MinOrders = min(result.MinOrders, orders)
		result.Days = append(result.Days, dayStat{
			Date: date, Label: cursor.Format("02.01"), Buyers: buyers, Orders: orders,
			BuyersBar: buyers * 100 / result.MaxOrders, OrdersBar: orders * 100 / result.MaxOrders,
		})
	}
	var smallest, largest []string
	for _, day := range result.Days {
		if day.Orders == result.MinOrders {
			smallest = append(smallest, day.Label)
		}
		if day.Orders == result.MaxOrders {
			largest = append(largest, day.Label)
		}
	}
	result.MinDays, result.MaxDays = strings.Join(smallest, ", "), strings.Join(largest, ", ")
}

func purchasePatterns(result *statistics, orders []purchase, units map[int64]frequency) {
	var bestID int64
	for id, entry := range units {
		if entry.Count > result.Best.Count ||
			(entry.Count == result.Best.Count &&
				(entry.Name < result.Best.Name || entry.Name == result.Best.Name && id < bestID)) {
			bestID, result.Best = id, entry
		}
	}
	companions, combinations := map[string]frequency{}, map[string]frequency{}
	for _, order := range orders {
		var ids, names []string
		hasBest := false
		for _, line := range order.Items {
			ids = append(ids, strconv.FormatInt(line.ID, 10))
			names = append(names, line.Name)
			hasBest = hasBest || line.ID == bestID
		}
		if len(ids) >= 2 {
			addFrequency(combinations, strings.Join(ids, ","), strings.Join(names, " + "))
		}
		if hasBest {
			for _, line := range order.Items {
				if line.ID != bestID {
					addFrequency(companions, strconv.FormatInt(line.ID, 10), line.Name)
				}
			}
		}
	}
	result.DistinctBaskets = len(combinations)
	result.Companions = ranked(companions, false)
	result.Common = ranked(combinations, false)
	result.Rare = ranked(combinations, true)
}

func addFrequency(items map[string]frequency, key, name string) {
	items[key] = frequency{Name: name, Count: items[key].Count + 1}
}

func ranked(items map[string]frequency, ascending bool) []frequency {
	values := make([]frequency, 0, len(items))
	for _, item := range items {
		values = append(values, item)
	}
	slices.SortFunc(values, func(a, b frequency) int {
		if a.Count == b.Count {
			return strings.Compare(a.Name, b.Name)
		}
		if (a.Count < b.Count) == ascending {
			return -1
		}
		return 1
	})
	return values[:min(3, len(values))]
}
