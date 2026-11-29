-- CreateProduct
INSERT INTO product (name, category_id, price, available_stock, supplier_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, category_id, price, available_stock, last_update_date, supplier_id;

-- DecreaseProductStock
UPDATE product
SET available_stock = available_stock - $1,
    last_update_date = CURRENT_DATE
WHERE id = $2 AND available_stock >= $1
RETURNING id;

-- GetProductByID
SELECT id, name, category_id, price, available_stock, last_update_date, supplier_id
FROM product
WHERE id = $1;

-- GetAllProducts
SELECT id, name, category_id, price, available_stock, last_update_date, supplier_id
FROM product
WHERE available_stock > 0;

-- DeleteProduct
DELETE FROM product WHERE id = $1;
