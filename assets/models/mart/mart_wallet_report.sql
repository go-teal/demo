{{ define "profile.yaml" }}
    connection: 'default'
    materialization: 'view'
{{ end }}

SELECT * FROM {{ Ref("dds.fact_transactions") }}
