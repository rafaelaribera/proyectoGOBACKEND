INSERT INTO products (sku, name, price, stock) VALUES
                                                   ('SKU-001','Cuaderno rayado', 12.50, 100),
                                                   ('SKU-002','Lápiz HB',        2.00,  500),
                                                   ('SKU-003','Borrador blanco', 3.50,  200)
    ON CONFLICT (sku) DO NOTHING;