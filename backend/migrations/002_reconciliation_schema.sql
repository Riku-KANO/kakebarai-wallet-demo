-- Merchant payouts table
CREATE TABLE IF NOT EXISTS merchant_payouts (
    id VARCHAR(36) PRIMARY KEY,
    merchant_id VARCHAR(255) NOT NULL,
    period_start TIMESTAMP NOT NULL,
    period_end TIMESTAMP NOT NULL,
    total_amount BIGINT NOT NULL,
    fee_amount BIGINT NOT NULL,
    net_amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'JPY',
    status VARCHAR(20) NOT NULL,
    payment_count INT NOT NULL,
    processed_at TIMESTAMP,
    failed_at TIMESTAMP,
    failure_reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(merchant_id, period_start, period_end)
);

CREATE INDEX idx_merchant_payouts_merchant_id ON merchant_payouts(merchant_id);
CREATE INDEX idx_merchant_payouts_period ON merchant_payouts(period_start, period_end);

-- PSP reconciliation records
CREATE TABLE IF NOT EXISTS reconciliation_records (
    id VARCHAR(36) PRIMARY KEY,
    psp_name VARCHAR(50) NOT NULL,
    external_id VARCHAR(255) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL,
    amount BIGINT NOT NULL,
    fee BIGINT,
    net_amount BIGINT,
    currency VARCHAR(3) NOT NULL DEFAULT 'JPY',
    psp_status VARCHAR(50),
    psp_timestamp TIMESTAMP NOT NULL,
    reconciliation_date DATE NOT NULL,
    matched_transaction_id VARCHAR(36),
    match_status VARCHAR(20) NOT NULL,
    mismatch_reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(psp_name, external_id, transaction_type)
);

CREATE INDEX idx_recon_records_psp ON reconciliation_records(psp_name, reconciliation_date);
CREATE INDEX idx_recon_records_match_status ON reconciliation_records(match_status);
CREATE INDEX idx_recon_records_external_id ON reconciliation_records(external_id);

-- Investigation cases for mismatches
CREATE TABLE IF NOT EXISTS investigation_cases (
    id VARCHAR(36) PRIMARY KEY,
    reconciliation_record_id VARCHAR(36),
    internal_transaction_id VARCHAR(36),
    case_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'OPEN',
    amount_difference BIGINT,
    description TEXT,
    resolution TEXT,
    resolved_by VARCHAR(255),
    resolved_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (reconciliation_record_id) REFERENCES reconciliation_records(id)
);

CREATE INDEX idx_investigation_status ON investigation_cases(status);
CREATE INDEX idx_investigation_severity ON investigation_cases(severity);

-- Webhook events tracking for idempotency
CREATE TABLE IF NOT EXISTS webhook_events (
    id VARCHAR(36) PRIMARY KEY,
    psp_name VARCHAR(50) NOT NULL,
    event_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    error_message TEXT,
    retry_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(psp_name, event_id)
);

CREATE INDEX idx_webhook_events_psp ON webhook_events(psp_name, event_type);
CREATE INDEX idx_webhook_events_status ON webhook_events(status);