-- CreateClient
INSERT INTO client (client_name, client_surname, birthday, gender, address_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, client_name, client_surname, birthday, gender, registration_date, address_id;

-- GetClientByID
SELECT id, client_name, client_surname, birthday, gender, registration_date, address_id
FROM client
WHERE id = $1;

-- DeleteClient
DELETE FROM client WHERE id = $1;

-- GetClientsByNameAndSurname
SELECT id, client_name, client_surname, birthday, gender, registration_date, address_id
FROM client
WHERE ($1 = '' OR client_name ILIKE '%' || $1 || '%')
  AND ($2 = '' OR client_surname ILIKE '%' || $2 || '%')
ORDER BY registration_date DESC, id
LIMIT NULLIF($3, 0) OFFSET $4;

-- GetAllClients
SELECT id, client_name, client_surname, birthday, gender, registration_date, address_id
FROM client
ORDER BY registration_date DESC, id
LIMIT $1 OFFSET $2;

-- CountClients
SELECT COUNT(*) FROM client;

-- CountClientsByName
SELECT COUNT(*)
FROM client
WHERE ($1 = '' OR client_name ILIKE '%' || $1 || '%')
  AND ($2 = '' OR client_surname ILIKE '%' || $2 || '%');

-- UpdateClientAddress
UPDATE client
SET address_id = $1
WHERE id = $2;