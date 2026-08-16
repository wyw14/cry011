CREATE INDEX IF NOT EXISTS idx_parcels_station_status ON parcels(station_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_parcels_creator ON parcels(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_parcels_tags ON parcels USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_parcel_time ON comments(parcel_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_station_time ON audit_events(station_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
