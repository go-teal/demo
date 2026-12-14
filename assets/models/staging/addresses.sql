{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'table'
    is_data_framed: true
{{ end }}

SELECT
    id,
    wallet_id,
    wallet_address,
    currency
FROM raw_source.addresses
