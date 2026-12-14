SELECT
    SHA2(CONCAT(wallet_address, currency), 256) AS pk_id,
    wallet_address AS wallet_address,
    currency
FROM {{ Ref("staging.addresses") }}
