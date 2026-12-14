SELECT
    lower(hex(SHA256(concat(wallet_address, currency)))) AS pk_id,
    wallet_address AS wallet_address,
    currency
FROM {{ Ref("staging.addresses") }}
