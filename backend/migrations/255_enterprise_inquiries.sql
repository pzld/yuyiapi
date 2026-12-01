CREATE TABLE enterprise_inquiries (
    id BIGSERIAL PRIMARY KEY,
    company_name VARCHAR(160) NOT NULL,
    contact_method VARCHAR(160) NOT NULL,
    contact_name VARCHAR(80) NOT NULL,
    requirements VARCHAR(2000) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (length(trim(company_name)) > 0),
    CHECK (length(trim(contact_method)) > 0),
    CHECK (length(trim(contact_name)) > 0)
);
