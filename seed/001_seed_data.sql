INSERT INTO users (name, email, password_hash, role)
VALUES (
    'Admin',
    'admin@test.com',
    '$2a$10$7EqJtq98hPqEX7fNZaFWoOhi9fcTRmhd3JHks/VOJz76jX7S7Dnsa',
    'admin'
)
ON CONFLICT (email) DO NOTHING;

INSERT INTO equipment_categories (name, description)
VALUES
    ('laptops', 'Portable computers for study and work'),
    ('cameras', 'Photo and video recording equipment'),
    ('projectors', 'Presentation and classroom projectors')
ON CONFLICT (name) DO NOTHING;

INSERT INTO equipment (name, description, inventory_number, category_id, status)
VALUES
    ('Lenovo ThinkPad #001', '14-inch business laptop', 'LT-001', (SELECT id FROM equipment_categories WHERE name = 'laptops'), 'available'),
    ('Lenovo ThinkPad #002', '14-inch business laptop', 'LT-002', (SELECT id FROM equipment_categories WHERE name = 'laptops'), 'available'),
    ('Dell Latitude #003', '15-inch laptop for lab work', 'DL-003', (SELECT id FROM equipment_categories WHERE name = 'laptops'), 'available'),
    ('HP ProBook #004', 'General purpose laptop', 'HP-004', (SELECT id FROM equipment_categories WHERE name = 'laptops'), 'maintenance'),
    ('MacBook Air #005', 'Lightweight laptop for presentations', 'MBA-005', (SELECT id FROM equipment_categories WHERE name = 'laptops'), 'available'),
    ('Canon EOS #006', 'DSLR camera body', 'CE-006', (SELECT id FROM equipment_categories WHERE name = 'cameras'), 'available'),
    ('Canon EOS #007', 'DSLR camera body', 'CE-007', (SELECT id FROM equipment_categories WHERE name = 'cameras'), 'available'),
    ('Sony Alpha #008', 'Mirrorless camera kit', 'SA-008', (SELECT id FROM equipment_categories WHERE name = 'cameras'), 'available'),
    ('Nikon D5600 #009', 'Camera with standard lens', 'ND-009', (SELECT id FROM equipment_categories WHERE name = 'cameras'), 'inactive'),
    ('GoPro Hero #010', 'Action camera kit', 'GP-010', (SELECT id FROM equipment_categories WHERE name = 'cameras'), 'available'),
    ('Epson Projector #011', 'Portable classroom projector', 'EP-011', (SELECT id FROM equipment_categories WHERE name = 'projectors'), 'available'),
    ('Epson Projector #012', 'Portable classroom projector', 'EP-012', (SELECT id FROM equipment_categories WHERE name = 'projectors'), 'available'),
    ('BenQ Projector #013', 'Full HD projector', 'BQ-013', (SELECT id FROM equipment_categories WHERE name = 'projectors'), 'maintenance'),
    ('ViewSonic Projector #014', 'Presentation projector', 'VS-014', (SELECT id FROM equipment_categories WHERE name = 'projectors'), 'available'),
    ('Acer Projector #015', 'Compact projector', 'AP-015', (SELECT id FROM equipment_categories WHERE name = 'projectors'), 'available')
ON CONFLICT (inventory_number) DO NOTHING;
