package main

import (
	"context"
	"database/sql"
	"strings"
)

type productStat struct {
	Name                             string
	Count, Issued, Paid, Outstanding int64
}

type analytics struct {
	Total        productStat
	Products     []productStat
	Most, Fewest string
}

func readAnalytics(ctx context.Context, db *sql.DB) (analytics, error) {
	const query = `
WITH totals_by_loan AS (
    SELECT loan_id, SUM(amount) AS paid FROM payments GROUP BY loan_id
)
SELECT p.name, COUNT(l.id),
       COALESCE(SUM(l.principal), 0),
       COALESCE(SUM(t.paid), 0),
       COALESCE(SUM(l.principal - COALESCE(t.paid, 0)), 0)
FROM products p
LEFT JOIN loans l ON l.product_id = p.id
LEFT JOIN totals_by_loan t ON t.loan_id = l.id
GROUP BY p.id, p.name
ORDER BY COUNT(l.id) DESC, p.name`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return analytics{}, err
	}
	defer rows.Close()

	var result analytics
	for rows.Next() {
		var p productStat
		if err := rows.Scan(&p.Name, &p.Count, &p.Issued, &p.Paid, &p.Outstanding); err != nil {
			return analytics{}, err
		}
		result.Products = append(result.Products, p)
		result.Total.Count += p.Count
		result.Total.Issued += p.Issued
		result.Total.Paid += p.Paid
		result.Total.Outstanding += p.Outstanding
	}
	if err := rows.Err(); err != nil {
		return analytics{}, err
	}
	if len(result.Products) == 0 {
		result.Most, result.Fewest = "—", "—"
		return result, nil
	}
	maximum, minimum := result.Products[0].Count, result.Products[len(result.Products)-1].Count
	var most, fewest []string
	for _, p := range result.Products {
		if p.Count == maximum {
			most = append(most, p.Name)
		}
		if p.Count == minimum {
			fewest = append(fewest, p.Name)
		}
	}
	result.Most, result.Fewest = strings.Join(most, ", "), strings.Join(fewest, ", ")
	return result, nil
}
