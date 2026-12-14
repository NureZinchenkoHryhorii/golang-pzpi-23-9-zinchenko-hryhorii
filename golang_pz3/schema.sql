CREATE TABLE IF NOT EXISTS clients (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    phone TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS branches (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    address TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    annual_rate INTEGER NOT NULL CHECK (annual_rate BETWEEN 0 AND 100),
    term_months INTEGER NOT NULL CHECK (term_months BETWEEN 1 AND 120)
);

CREATE TABLE IF NOT EXISTS loans (
    id INTEGER PRIMARY KEY,
    number TEXT NOT NULL UNIQUE,
    client_id INTEGER NOT NULL REFERENCES clients(id) ON DELETE RESTRICT,
    branch_id INTEGER NOT NULL REFERENCES branches(id) ON DELETE RESTRICT,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    principal INTEGER NOT NULL CHECK (principal BETWEEN 1 AND 1000000000),
    issued_on TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS payments (
    id INTEGER PRIMARY KEY,
    loan_id INTEGER NOT NULL REFERENCES loans(id) ON DELETE RESTRICT,
    amount INTEGER NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    paid_on TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS loans_client_idx ON loans(client_id);
CREATE INDEX IF NOT EXISTS loans_branch_idx ON loans(branch_id);
CREATE INDEX IF NOT EXISTS loans_product_idx ON loans(product_id);
CREATE INDEX IF NOT EXISTS payments_loan_idx ON payments(loan_id);
