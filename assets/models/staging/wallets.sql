{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'table'
    is_data_framed: false
{{ end }}

SELECT
    id,
    name,
    ledger_id,
    wallet_address,
    currency,
    ticker,
    contract_id,
    raw_balance,
    created_at,
    updated_at
FROM raw_source.wallets
