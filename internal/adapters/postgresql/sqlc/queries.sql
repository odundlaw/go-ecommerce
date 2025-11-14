-- name: ListProducts :many
SELECT * FROM products;

-- name: FindProductsByID :many
SELECT * FROM products WHERE id = ANY($1::bigint[]);


-- name: FindProductByID :one
SELECT * FROM products WHERE id = $1;

-- name: CreateOrder :one
INSERT INTO orders(customer_id) VALUES($1) RETURNING *;

-- name: CreateOrderItems :one
INSERT INTO order_items(order_id, product_id, quantity, price_cents)
VALUES ($1, $2, $3, $4) RETURNING *;
