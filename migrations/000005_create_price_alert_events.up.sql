CREATE TABLE IF NOT EXISTS price_alert_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    alert_id UUID NOT NULL REFERENCES price_alerts(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    current_price NUMERIC(14, 2) NOT NULL,
    target_price NUMERIC(14, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(alert_id, current_price)
);

CREATE INDEX IF NOT EXISTS idx_price_alert_events_created_at
ON price_alert_events(created_at DESC);
