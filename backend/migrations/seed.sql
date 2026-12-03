BEGIN;

-- Seed products
INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'COF-001',
    'Arabika Coffee',
    85000,
    20
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'COF-002',
    'Robusta Coffee',
    50000,
    30
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'TEA-001',
    'Green Tea',
    18000,
    15
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'MIL-001',
    'Fresh Milk',
    30000,
    40
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'COF-003',
    'Espresso Blend',
    65000,
    27
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'COF-004',
    'Colombian Coffee Beans',
    135000,
    20
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'TEA-002',
    'Earl Grey Tea',
    110000,
    8
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'TEA-003',
    'Matcha Powder',
    120000,
    12
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'MIL-002',
    'Oat Milk',
    65000,
    35
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'MIL-003',
    'Almond Milk',
    68000,
    25
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'SUG-001',
    'Brown Sugar',
    55000,
    30
)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO products (
    sku,
    name,
    price,
    stock
)
VALUES (
    'SYR-001',
    'Vanilla Syrup',
    150000,
    20
)
ON CONFLICT (sku) DO NOTHING;


-- Seed sales orders
DO $$
DECLARE
    sample RECORD;
    product_id INT;
    product_price INT;
    available_stock INT;
    new_order_id INT;
BEGIN

    FOR sample IN
        SELECT
            customer,
            sku,
            qty
        FROM (
            VALUES
                ('StockFlow Seed Order 1', 'COF-002', 2),
                ('StockFlow Seed Order 2', 'SYR-001', 3)
        ) AS seed (
            customer,
            sku,
            qty
        )
    LOOP

        -- Skip existing orders
        IF EXISTS (
            SELECT 1
            FROM sales_orders
            WHERE customer = sample.customer
        ) THEN
            CONTINUE;
        END IF;

        -- Get product data
        SELECT
            id,
            price,
            stock
        INTO
            product_id,
            product_price,
            available_stock
        FROM products
        WHERE sku = sample.sku
        FOR UPDATE;

        IF NOT FOUND THEN
            RAISE EXCEPTION
                'Product % not found',
                sample.sku;
        END IF;

        -- Check stock
        IF available_stock < sample.qty THEN
            RAISE EXCEPTION
                'Insufficient stock for %',
                sample.sku;
        END IF;

        -- Save order
        INSERT INTO sales_orders (
            customer,
            total
        )
        VALUES (
            sample.customer,
            product_price * sample.qty
        )
        RETURNING id INTO new_order_id;

        -- Save order item
        INSERT INTO sales_order_items (
            order_id,
            sku,
            qty,
            unit_price
        )
        VALUES (
            new_order_id,
            sample.sku,
            sample.qty,
            product_price
        );

        -- Update stock
        UPDATE products
        SET stock = stock - sample.qty
        WHERE id = product_id;

        -- Record movement
        INSERT INTO stock_movements (
            product_id,
            type,
            qty,
            note
        )
        VALUES (
            product_id,
            'out',
            sample.qty,
            'Seed sales order'
        );

    END LOOP;

END $$;

COMMIT;
