{{ define "profile.yaml" }}
    connection: 'test_mysql'
    materialization: 'table'
    persist_inputs: true
    is_data_framed: true
{{ end }}

SELECT
    SHA2(CONCAT(wallet_address, currency), 256) AS pk_id,
    id AS address_id,
    wallet_address AS wallet_address,
    currency
FROM {{ Ref("staging.addresses") }}
