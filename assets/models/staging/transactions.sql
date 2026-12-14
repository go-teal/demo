{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'table'
{{ end }}

SELECT
    id,
    tx_created_on,
    tx_hash,
    currency,
    amount,
    wallet_address,
    tx_index,
    is_suspicious
FROM raw_source.transactions
