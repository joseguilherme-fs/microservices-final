CREATE DATABASE IF NOT EXISTS orders;
CREATE DATABASE IF NOT EXISTS payments;
CREATE DATABASE IF NOT EXISTS shipping;

USE orders;

CREATE TABLE IF NOT EXISTS products (
  id VARCHAR(255) NOT NULL,
  name VARCHAR(255) NOT NULL,
  price DECIMAL(10, 2) NOT NULL,
  PRIMARY KEY (id)
);

INSERT INTO products (id, name, price) VALUES
('product-1', 'Laptop', 1200.00),
('product-2', 'Mouse', 25.00),
('product-3', 'Keyboard', 75.50);