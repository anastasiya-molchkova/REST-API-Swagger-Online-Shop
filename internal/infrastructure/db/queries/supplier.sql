-- GetSupplierByID
SELECT id, name, address_id, phone_number FROM supplier WHERE id = $1;

-- GetAllSuppliers
SELECT id, name, address_id, phone_number FROM supplier;

-- CreateSupplier
INSERT INTO supplier (name, address_id, phone_number)
VALUES ($1, $2, $3)
RETURNING id, name, address_id, phone_number;

-- UpdateSupplierAddress
UPDATE supplier SET address_id = $1 WHERE id = $2;

-- DeleteSupplier
DELETE FROM supplier WHERE id = $1;