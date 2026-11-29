-- GetCategoryByID
SELECT id, name
FROM category
WHERE id = $1;