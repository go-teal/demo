{{ define "profile.yaml" }}
    connection: 'default'
{{ end }}
SELECT pk_id, COUNT(pk_id) AS c FROM {{ Ref("dds.dim_addresses") }} GROUP BY pk_id HAVING COUNT(pk_id) > 1
