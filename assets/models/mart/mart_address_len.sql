{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'table'
    persist_inputs: true
{{ end }}

SELECT
    address_id,
    CHAR_LENGTH(wallet_address) AS address_len
FROM {{ Ref("mart2.mart_addresses") }}
