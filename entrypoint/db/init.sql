CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE IF NOT EXISTS vehicle_locations (
    id SERIAL PRIMARY KEY,
    vehicle_id VARCHAR(50) NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    "timestamp" BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vehicle_id_timestamp_desc ON vehicle_locations (vehicle_id, "timestamp" DESC);
CREATE INDEX IF NOT EXISTS idx_vehicle_id_timestamp_range ON vehicle_locations (vehicle_id, "timestamp");

CREATE TABLE IF NOT EXISTS geofences (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    geom GEOMETRY(Geometry, 4326) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_geofences_geom ON geofences USING GIST (geom);

INSERT INTO geofences (name, description, geom)
VALUES (
    'Titik Geofence Halte CBD Ciledug',
    'Area tes untuk geofence 50m di sekitar Halte CBD Ciledug',
    ST_SetSRID(ST_MakePoint(106.70905, -6.22364), 4326)
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO geofences (name, description, geom)
VALUES (
    'Titik Geofence Halte Puri Beta 1',
    'Area tes untuk geofence 50m di sekitar Halte Puri Beta 1',
    ST_SetSRID(ST_MakePoint(106.72602, -6.23054), 4326)
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO geofences (name, description, geom)
VALUES (
    'Titik Geofence Halte Petukangan Utara',
    'Area tes untuk geofence 50m di sekitar Halte Petukangan Utara',
    ST_SetSRID(ST_MakePoint(106.74797, -6.23648), 4326)
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO geofences (name, description, geom)
VALUES (
    'Titik Geofence Halte CSW',
    'Area tes untuk geofence 50m di sekitar CSW',
    ST_SetSRID(ST_MakePoint(106.79839, -6.23989), 4326)
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO geofences (name, description, geom)
VALUES (
    'Titik Geofence Halte Tegal Mampang (Tendean)',
    'Area tes untuk geofence 50m di sekitar Halte Tegal Mampang (Tendean)',
    ST_SetSRID(ST_MakePoint(106.83091, -6.24018), 4326)
)
ON CONFLICT (name) DO NOTHING;

