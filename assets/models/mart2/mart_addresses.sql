{{ define "profile.yaml" }}
    connection: 'test_clickhouse'
    materialization: 'table'
    persist_inputs: true
    is_data_framed: true
{{ end }}

SELECT
    lower(hex(SHA256(concat(coalesce(wallet_address, ''), coalesce(currency, ''))))) AS pk_id,
    id AS address_id,
    wallet_address AS wallet_address,
    currency
FROM {{ Ref("staging.addresses") }}
