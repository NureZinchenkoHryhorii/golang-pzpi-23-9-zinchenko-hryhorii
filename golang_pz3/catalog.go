package main

type field struct {
	Key, Label, Kind string
	Ref              *reference
	Min, Max         int64
}

type reference struct {
	Table, LabelColumn string
}

type resource struct {
	Key, Title, Singular string
	Fields               []field
}

var catalog = []resource{
	{"loans", "Кредити", "кредит", []field{
		{Key: "number", Label: "Номер договору", Kind: "text"},
		{Key: "client_id", Label: "Клієнт", Ref: &reference{"clients", "name"}},
		{Key: "branch_id", Label: "Відділення", Ref: &reference{"branches", "name"}},
		{Key: "product_id", Label: "Продукт", Ref: &reference{"products", "name"}},
		{Key: "principal", Label: "Сума, ₴", Kind: "number", Min: 1, Max: 1000000000},
		{Key: "issued_on", Label: "Дата видачі", Kind: "date"},
	}},
	{"payments", "Платежі", "платіж", []field{
		{Key: "loan_id", Label: "Номер договору", Ref: &reference{"loans", "number"}},
		{Key: "amount", Label: "Сума, ₴", Kind: "number", Min: 1, Max: 1000000000},
		{Key: "paid_on", Label: "Дата платежу", Kind: "date"},
	}},
	{"clients", "Клієнти", "клієнта", []field{
		{Key: "name", Label: "Ім’я та прізвище", Kind: "text"},
		{Key: "phone", Label: "Телефон", Kind: "tel"},
	}},
	{"branches", "Відділення", "відділення", []field{
		{Key: "name", Label: "Назва", Kind: "text"},
		{Key: "address", Label: "Адреса", Kind: "text"},
	}},
	{"products", "Кредитні продукти", "продукт", []field{
		{Key: "name", Label: "Назва", Kind: "text"},
		{Key: "annual_rate", Label: "Річна ставка, %", Kind: "number", Max: 100},
		{Key: "term_months", Label: "Строк, міс.", Kind: "number", Min: 1, Max: 120},
	}},
}

func findResource(key string) *resource {
	for i := range catalog {
		if catalog[i].Key == key {
			return &catalog[i]
		}
	}
	return nil
}
