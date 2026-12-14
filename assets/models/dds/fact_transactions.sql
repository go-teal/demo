{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'incremental'
{{ end }}

WITH source AS (
    SELECT
        lower(hex(SHA256(concat(t.tx_hash, t.currency, t.wallet_address, toString(t.tx_index))))) AS pk_id,
        toDecimal128(t.amount, 0) AS amount,
        t.tx_created_on AS tx_created_on,
        toDate32(t.tx_created_on) AS tx_date,
        formatDateTime(toDateTime(t.tx_created_on), '%Y-%m-%d %H:00:00') AS tx_hour,
        t.tx_hash AS tx_hash,
        lower(hex(SHA256(concat(t.wallet_address, t.currency)))) AS fk_address_id,
        t.tx_index AS tx_index
    FROM {{ Ref("staging.transactions") }} AS t
    INNER JOIN {{ Ref("dds.dim_addresses") }} AS a
        ON a.wallet_address = t.wallet_address
        AND a.currency = t.currency
)
SELECT
    pk_id,
    amount,
    tx_created_on,
    tx_date,
    tx_hour,
    tx_hash,
    fk_address_id,
    tx_index
FROM source
{% if IsIncremental() %}
WHERE tx_date > (SELECT coalesce(maxOrNull(tx_created_on), toDate32('1900-01-01')) FROM {{ this() }})
{% endif %}
