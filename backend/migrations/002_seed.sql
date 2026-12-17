-- 002_seed.sql  –  sample users, drivers and addresses for local development
-- Run: psql -h localhost -U uber -d uber_clone -f backend/migrations/002_seed.sql

BEGIN;

-- passwords are "password123" bcrypt-hashed (cost 4 for speed in dev)
INSERT INTO users (id, email, password_hash, name, role, phone)
VALUES
  ('00000000-0000-0000-0000-000000000001', 'rider@uber.local',  '$2a$04$mock.HashForLocalDevOnlyUseA', 'Alice Rider',    'rider',  '+15550001111'),
  ('00000000-0000-0000-0000-000000000002', 'rider2@uber.local', '$2a$04$mock.HashForLocalDevOnlyUseA', 'Bob Rider',      'rider',  '+15550002222'),
  ('00000000-0000-0000-0000-000000000003', 'driver@uber.local','$2a$04$mock.HashForLocalDevOnlyUseA', 'Charlie Driver',  'driver', '+15550003333'),
  ('00000000-0000-0000-0000-000000000004', 'driver2@uber.local','$2a$04$mock.HashForLocalDevOnlyUseA', 'Dana Driver',    'driver', '+15550004444')
ON CONFLICT (id) DO NOTHING;

INSERT INTO drivers (user_id, vehicle_model, vehicle_color, license_plate, is_online, current_lat, current_lon, location_updated)
VALUES
  ('00000000-0000-0000-0000-000000000003', 'Toyota Camry', 'White',  'DEV-001', TRUE, 40.7580, -73.9855, now()),
  ('00000000-0000-0000-0000-000000000004', 'Honda Civic',  'Black',  'DEV-002', TRUE, 40.7600, -73.9870, now())
ON CONFLICT (user_id) DO NOTHING;

COMMIT;