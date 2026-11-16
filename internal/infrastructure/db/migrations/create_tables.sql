-- Адреса
CREATE TABLE IF NOT EXISTS address 
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country VARCHAR(60) NOT NULL,
    city VARCHAR(60) NOT NULL,
    street TEXT NOT NULL
);

-- Изображения товаров
CREATE TABLE IF NOT EXISTS images
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image BYTEA NOT NULL
);

-- Поставщики
CREATE TABLE IF NOT EXISTS supplier
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    address_id UUID,
    CONSTRAINT fk_supplier_address_id FOREIGN KEY (address_id) REFERENCES address(id) ON DELETE SET NULL,
    phone_number TEXT NOT NULL
);

-- Категории товаров
CREATE TABLE IF NOT EXISTS category
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL
);

-- Товары
CREATE TABLE IF NOT EXISTS product
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    category_id UUID,
    CONSTRAINT fk_product_category_id FOREIGN KEY (category_id) REFERENCES category(id) ON DELETE SET NULL, 
    price DECIMAL(10, 2) DEFAULT 0.0 CHECK (price >= 0.0),
    available_stock INT DEFAULT 0 CHECK (available_stock >= 0),
    last_update_date DATE,
    supplier_id UUID,
    CONSTRAINT fk_product_supplier_id FOREIGN KEY (supplier_id) REFERENCES supplier(id) ON DELETE SET NULL
);

-- Картинки товаров
CREATE TABLE IF NOT EXISTS product_images
(
    product_id UUID,
    image_id UUID,
    PRIMARY KEY (product_id, image_id),
    CONSTRAINT fk_pim_product_id FOREIGN KEY (product_id) REFERENCES product(id) ON DELETE CASCADE,
    CONSTRAINT fk_pim_image_id FOREIGN KEY (image_id) REFERENCES images(id) ON DELETE CASCADE
);

-- Клиент
CREATE TABLE IF NOT EXISTS client
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_name VARCHAR(50) NOT NULL,
    client_surname VARCHAR(50),
    birthday DATE,
    gender VARCHAR(10) CHECK (gender IN ('male', 'female')),
    registration_date DATE DEFAULT CURRENT_DATE,
    address_id UUID,
    CONSTRAINT fk_client_address_id FOREIGN KEY (address_id) REFERENCES address(id) ON DELETE SET NULL
);