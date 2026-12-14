{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'table'
    persist_inputs: true
{{ end }}

SELECT
    address_id,
    lengthUTF8(coalesce(wallet_address, '')) AS address_len
FROM {{ Ref("mart2.mart_addresses") }}
