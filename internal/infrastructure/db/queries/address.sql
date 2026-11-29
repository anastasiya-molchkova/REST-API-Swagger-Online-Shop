-- GetAddressByID
SELECT id, country, city, street
FROM address
WHERE id = $1;

-- FindAddress
SELECT id, country, city, street
FROM address
WHERE LOWER(TRIM(country)) = LOWER(TRIM($1))
  AND LOWER(TRIM(city)) = LOWER(TRIM($2))
  AND LOWER(TRIM(street)) = LOWER(TRIM($3))
LIMIT 1;

-- CreateAddress
INSERT INTO address (country, city, street)
VALUES ($1, $2, $3)
RETURNING id, country, city, street;