-- GetImagesByProductID
SELECT i.id, i.image 
FROM images i
JOIN product_images pi ON i.id = pi.image_id
WHERE pi.product_id = $1;

-- GetImageByID
SELECT id, image FROM images WHERE id = $1;

-- CreateImage
INSERT INTO images (image) VALUES ($1) RETURNING id, image;

-- UpdateImage
UPDATE images SET image = $1 WHERE id = $2 RETURNING id, image;

-- DeleteImage
DELETE FROM images WHERE id = $1;

-- LinkImageToProduct
INSERT INTO product_images (product_id, image_id) VALUES ($1, $2);

-- UnlinkImageFromProduct
DELETE FROM product_images WHERE image_id = $1;