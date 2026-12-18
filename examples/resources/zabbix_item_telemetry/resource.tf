data "zabbix_host" "example" {
  host = "otel-demo"
}

resource "zabbix_item_telemetry" "p95_latency" {
  hostid      = data.zabbix_host.example.id
  name        = "Span latency p95"
  key         = "telemetry.span.latency.p95"
  signal_type = "traces"
  valuetype   = "text"
  delay       = "1m"

  aggregated_column {
    function   = "percentile"
    column     = "Duration"
    percentile = "95"
    alias      = "p95"
  }

  condition {
    column   = "ServiceName"
    operator = "equals"
    value    = "checkout"
  }
}
