-- Backup script for coursework project "Geometry Figure".
-- Target DBMS: PostgreSQL 14+.

DROP TABLE IF EXISTS calculation_history CASCADE;
DROP TABLE IF EXISTS figures CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS roles CASCADE;

CREATE TABLE roles (
  id SERIAL PRIMARY KEY,
  code VARCHAR(32) NOT NULL UNIQUE,
  name VARCHAR(80) NOT NULL,
  can_edit BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  role_id INTEGER NOT NULL REFERENCES roles(id),
  name VARCHAR(120) NOT NULL,
  email VARCHAR(160) NOT NULL UNIQUE,
  age INTEGER CHECK (age IS NULL OR age BETWEEN 0 AND 120),
  password_salt TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE categories (
  id SERIAL PRIMARY KEY,
  name VARCHAR(120) NOT NULL UNIQUE,
  description TEXT
);

CREATE TABLE figures (
  id SERIAL PRIMARY KEY,
  category_id INTEGER NOT NULL REFERENCES categories(id),
  name VARCHAR(140) NOT NULL,
  type VARCHAR(32) NOT NULL CHECK (type IN ('circle', 'rectangle', 'triangle', 'sphere')),
  color VARCHAR(16) NOT NULL DEFAULT '#2878d8',
  dimensions JSONB NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE calculation_history (
  id SERIAL PRIMARY KEY,
  figure_id INTEGER NOT NULL REFERENCES figures(id) ON DELETE CASCADE,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  area NUMERIC(12, 2),
  perimeter NUMERIC(12, 2),
  volume NUMERIC(12, 2),
  formula TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO roles(code, name, can_edit) VALUES
  ('viewer', 'Наблюдатель', FALSE),
  ('editor', 'Редактор', TRUE),
  ('admin', 'Администратор', TRUE);

INSERT INTO users(role_id, name, email, age, password_salt, password_hash) VALUES
  (3, 'Чечетин Валерий Владимирович', 'valeriy.chechetin@example.com', 19, 'runtime-generated-salt', 'pbkdf2-hmac-sha256-hash'),
  (2, 'Анна Геометриева', 'anna.geo@example.com', 21, 'runtime-generated-salt', 'pbkdf2-hmac-sha256-hash'),
  (1, 'Иван Наблюдатель', 'viewer@example.com', 20, 'runtime-generated-salt', 'pbkdf2-hmac-sha256-hash');

INSERT INTO categories(name, description) VALUES
  ('Плоские фигуры', 'Круги, прямоугольники и другие фигуры на плоскости.'),
  ('Многоугольники', 'Фигуры с несколькими сторонами и углами.'),
  ('Объемные тела', 'Пространственные фигуры, для которых рассчитывается объем.'),
  ('Учебные шаблоны', 'Демонстрационные фигуры для проверки формул.');

INSERT INTO figures(category_id, name, type, color, dimensions) VALUES
  (1, 'Круг R=5', 'circle', '#2878d8', '{"radius": 5}'),
  (1, 'Прямоугольник 8x4', 'rectangle', '#2f9e44', '{"width": 8, "height": 4}'),
  (2, 'Треугольник 6-5-5', 'triangle', '#f08c00', '{"base": 6, "height": 4, "sideA": 5, "sideB": 5, "sideC": 6}'),
  (3, 'Сфера R=3', 'sphere', '#9c36b5', '{"radius": 3}');

-- Views.
CREATE OR REPLACE VIEW v_figure_catalog AS
SELECT
  f.id,
  f.name,
  f.type,
  f.color,
  c.name AS category,
  f.dimensions,
  f.updated_at
FROM figures f
JOIN categories c ON c.id = f.category_id;

CREATE OR REPLACE VIEW v_category_stats AS
SELECT
  c.id,
  c.name,
  COUNT(f.id) AS figure_count
FROM categories c
LEFT JOIN figures f ON f.category_id = c.id
GROUP BY c.id, c.name;

CREATE OR REPLACE VIEW v_user_activity AS
SELECT
  u.id,
  u.name,
  u.email,
  r.code AS role_code,
  COUNT(ch.id) AS calculation_count,
  MAX(ch.created_at) AS last_calculation_at
FROM users u
JOIN roles r ON r.id = u.role_id
LEFT JOIN calculation_history ch ON ch.user_id = u.id
GROUP BY u.id, u.name, u.email, r.code;

-- Functions.
CREATE OR REPLACE FUNCTION fn_circle_area(radius NUMERIC)
RETURNS NUMERIC AS $$
BEGIN
  IF radius <= 0 THEN
    RAISE EXCEPTION 'radius must be positive';
  END IF;
  RETURN ROUND((PI() * radius * radius)::NUMERIC, 2);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_rectangle_area(width NUMERIC, height NUMERIC)
RETURNS NUMERIC AS $$
BEGIN
  IF width <= 0 OR height <= 0 THEN
    RAISE EXCEPTION 'width and height must be positive';
  END IF;
  RETURN ROUND((width * height)::NUMERIC, 2);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_sphere_volume(radius NUMERIC)
RETURNS NUMERIC AS $$
BEGIN
  IF radius <= 0 THEN
    RAISE EXCEPTION 'radius must be positive';
  END IF;
  RETURN ROUND(((4.0 / 3.0) * PI() * radius * radius * radius)::NUMERIC, 2);
END;
$$ LANGUAGE plpgsql;

-- Procedures.
CREATE OR REPLACE PROCEDURE sp_create_category(p_name VARCHAR, p_description TEXT)
LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO categories(name, description) VALUES (p_name, p_description);
END;
$$;

CREATE OR REPLACE PROCEDURE sp_register_user(p_role_code VARCHAR, p_name VARCHAR, p_email VARCHAR, p_age INTEGER, p_password_salt TEXT, p_password_hash TEXT)
LANGUAGE plpgsql AS $$
DECLARE
  v_role_id INTEGER;
BEGIN
  SELECT id INTO v_role_id FROM roles WHERE code = p_role_code;
  IF v_role_id IS NULL THEN
    RAISE EXCEPTION 'role not found';
  END IF;
  INSERT INTO users(role_id, name, email, age, password_salt, password_hash)
  VALUES (v_role_id, p_name, p_email, p_age, p_password_salt, p_password_hash);
END;
$$;

CREATE OR REPLACE PROCEDURE sp_log_calculation(
  p_figure_id INTEGER,
  p_user_id INTEGER,
  p_area NUMERIC,
  p_perimeter NUMERIC,
  p_volume NUMERIC,
  p_formula TEXT
)
LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO calculation_history(figure_id, user_id, area, perimeter, volume, formula)
  VALUES (p_figure_id, p_user_id, p_area, p_perimeter, p_volume, p_formula);
END;
$$;

-- Triggers.
CREATE OR REPLACE FUNCTION trg_touch_figure_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_figures_updated_at
BEFORE UPDATE ON figures
FOR EACH ROW
EXECUTE FUNCTION trg_touch_figure_updated_at();

CREATE OR REPLACE FUNCTION trg_guard_category_delete()
RETURNS TRIGGER AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM figures WHERE category_id = OLD.id) THEN
    RAISE EXCEPTION 'category contains figures';
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_categories_delete_guard
BEFORE DELETE ON categories
FOR EACH ROW
EXECUTE FUNCTION trg_guard_category_delete();

CREATE OR REPLACE FUNCTION trg_validate_figure_dimensions()
RETURNS TRIGGER AS $$
BEGIN
  IF NEW.dimensions IS NULL OR jsonb_typeof(NEW.dimensions) <> 'object' THEN
    RAISE EXCEPTION 'dimensions must be a JSON object';
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_figures_dimensions_check
BEFORE INSERT OR UPDATE ON figures
FOR EACH ROW
EXECUTE FUNCTION trg_validate_figure_dimensions();
