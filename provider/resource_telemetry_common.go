package provider

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

// itemTypesTelemetry is the Zabbix item type the telemetry query resource
// represents; a read rejects anything else. See item_backend.go.
var itemTypesTelemetry = itemTypeSet{zabbix.TelemetryQueryCheck}

var telemetrySignals = map[string]string{"traces": "0", "metrics": "1", "logs": "2"}
var telemetryMetricPoints = map[string]string{"sum": "0", "gauge": "1", "histogram": "2", "exponential_histogram": "3"}
var telemetryFunctions = map[string]string{"min": "1", "max": "2", "avg": "3", "count": "4", "sum": "5", "percentile": "8"}
var telemetryEvalTypes = map[string]string{"and_or": "0", "and": "1", "or": "2", "custom": "3"}
var telemetryOperators = map[string]string{
	"equals": "0", "not_equals": "1", "contains": "2", "not_contains": "3",
	"gte": "5", "lte": "6", "exists": "12",
}

// FlexMetrics is the signal_type value the API uses for metrics.
const FlexMetrics zabbix.FlexString = "1"

func reverseMap(m map[string]string) map[string]string {
	r := make(map[string]string, len(m))
	for k, v := range m {
		r[v] = k
	}
	return r
}

func sortedKeys(m map[string]string) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

var (
	telemetrySignalsRev      = reverseMap(telemetrySignals)
	telemetryMetricPointsRev = reverseMap(telemetryMetricPoints)
	telemetryFunctionsRev    = reverseMap(telemetryFunctions)
	telemetryEvalTypesRev    = reverseMap(telemetryEvalTypes)
	telemetryOperatorsRev    = reverseMap(telemetryOperators)
)

var schemaTelemetry = map[string]*schema.Schema{
	"signal_type": {
		Type:         schema.TypeString,
		Required:     true,
		Description:  "Kind of telemetry to query, one of: " + strings.Join(sortedKeys(telemetrySignals), ", "),
		ValidateFunc: validation.StringInSlice(sortedKeys(telemetrySignals), false),
	},
	"metric_point_type": {
		Type:         schema.TypeString,
		Optional:     true,
		Description:  "Metric point type, one of: " + strings.Join(sortedKeys(telemetryMetricPoints), ", ") + ". Required when `signal_type` is `metrics`, and not allowed otherwise",
		ValidateFunc: validation.StringInSlice(sortedKeys(telemetryMetricPoints), false),
	},
	"column": {
		Type:        schema.TypeList,
		Optional:    true,
		Description: "A column to return as is. For a key-value column such as `SpanAttributes`, also set `attribute_key`. Column names follow the OpenTelemetry ClickHouse exporter schema, e.g. `ServiceName`, `SpanName`, `Duration`",
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				Description:  "Column name",
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			"attribute_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Key inside a key-value column",
			},
		}},
	},
	"aggregated_column": {
		Type:        schema.TypeList,
		Optional:    true,
		Description: "A column reduced to one value per time bucket",
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"function": {
				Type:         schema.TypeString,
				Required:     true,
				Description:  "Aggregation, one of: " + strings.Join(sortedKeys(telemetryFunctions), ", "),
				ValidateFunc: validation.StringInSlice(sortedKeys(telemetryFunctions), false),
			},
			"column": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Column to aggregate. Required for every function except `count`, where it is not allowed",
			},
			"percentile": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Percentile from 0 to 100, as a string. Required when `function` is `percentile`",
			},
			"alias": {
				Type:         schema.TypeString,
				Required:     true,
				Description:  "Name of the value in the item result. Unique per item and not `clock`",
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
		}},
	},
	"filter_type": {
		Type:         schema.TypeString,
		Optional:     true,
		Default:      "and_or",
		Description:  "How `condition` blocks combine, one of: " + strings.Join(sortedKeys(telemetryEvalTypes), ", "),
		ValidateFunc: validation.StringInSlice(sortedKeys(telemetryEvalTypes), false),
	},
	"filter_formula": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Expression over the `formula_id` of the conditions, e.g. `A and (B or C)`. Required when `filter_type` is `custom`",
	},
	"condition": {
		Type:        schema.TypeList,
		Optional:    true,
		Description: "A filter condition on the queried records",
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"column": {
				Type:         schema.TypeString,
				Required:     true,
				Description:  "Column the condition applies to",
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			"attribute_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Key inside a key-value column. Required for those columns",
			},
			"operator": {
				Type:         schema.TypeString,
				Required:     true,
				Description:  "Comparison, one of: " + strings.Join(sortedKeys(telemetryOperators), ", ") + ". Which apply depends on the column: text columns take equals, not_equals, contains and not_contains; numeric columns take equals, not_equals, gte and lte; key-value columns take equals, not_equals and exists",
				ValidateFunc: validation.StringInSlice(sortedKeys(telemetryOperators), false),
			},
			"value": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Value to compare with. Not used by `exists`",
			},
			"formula_id": {
				Type:     schema.TypeString,
				Optional: true,
				// the server numbers conditions A, B, ... itself when none is given
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return new == "" && old != ""
				},
				Description: "Capital letter that names the condition in `filter_formula`",
			},
		}},
	},
	"time_shift": {
		Type:        schema.TypeString,
		Optional:    true,
		Computed:    true,
		Description: "Minimum time between the end of the query range and now, e.g. `30s`. Server default is 15s",
	},
	"lookback_limit": {
		Type:        schema.TypeString,
		Optional:    true,
		Computed:    true,
		Description: "How far back the first query reaches, and the longest a catch-up query may be, e.g. `5m`. Server default is 10m",
	},
	"granularity": {
		Type:        schema.TypeString,
		Optional:    true,
		Computed:    true,
		Description: "Length of one result bucket, e.g. `1m`. Not longer than `lookback_limit`. Server default is 15s",
	},
}

func resourceItemTelemetry() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Zabbix telemetry query item (Zabbix 8.0+): an APM item that queries traces, metrics or logs from the telemetry data source and returns raw or aggregated values. The host must be monitored by a server or proxy that has the data source and `StartTelemetryQueryPollers` set. With more than one value in the result the item returns JSON, so use `valuetype` `text` and dependent items to pick single numbers out of it.",
		Create:      itemGetCreateWrapper(itemTelemetryModFunc, itemTelemetryReadFunc, itemTypesTelemetry),
		Read:        itemGetReadWrapper(itemTelemetryReadFunc, itemTypesTelemetry),
		Update:      itemGetUpdateWrapper(itemTelemetryModFunc, itemTelemetryReadFunc, itemTypesTelemetry),
		Delete:      resourceItemDelete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
			if err := itemTrendsCustomizeDiff(ctx, d, m); err != nil {
				return err
			}
			return telemetryCustomizeDiff(d)
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: mergeSchemas(itemCommonSchema, itemDelaySchema, schemaTelemetry),
	}
}

// telemetryCustomizeDiff rejects combinations the server would only refuse at
// apply time. Values that are not known yet are skipped.
func telemetryCustomizeDiff(d *schema.ResourceDiff) error {
	if signal, ok := d.Get("signal_type").(string); ok && signal != "" {
		_, hasPoint := d.GetOk("metric_point_type")
		if signal == "metrics" && !hasPoint {
			return fmt.Errorf("metric_point_type is required when signal_type is metrics")
		}
		if signal != "metrics" && hasPoint {
			return fmt.Errorf("metric_point_type is only allowed when signal_type is metrics")
		}
	}

	if _, ok := d.GetOk("column"); !ok {
		if _, ok := d.GetOk("aggregated_column"); !ok {
			return fmt.Errorf("at least one column or aggregated_column block is required")
		}
	}

	if aggs, ok := d.Get("aggregated_column").([]interface{}); ok {
		for i, a := range aggs {
			m, ok := a.(map[string]interface{})
			if !ok {
				continue
			}
			fn, _ := m["function"].(string)
			col, _ := m["column"].(string)
			pct, _ := m["percentile"].(string)
			switch {
			case fn == "count" && col != "":
				return fmt.Errorf("aggregated_column.%d: column is not allowed with function count", i)
			case fn != "" && fn != "count" && col == "":
				return fmt.Errorf("aggregated_column.%d: column is required with function %s", i, fn)
			case fn == "percentile" && pct == "":
				return fmt.Errorf("aggregated_column.%d: percentile is required with function percentile", i)
			case fn != "percentile" && pct != "":
				return fmt.Errorf("aggregated_column.%d: percentile is only allowed with function percentile", i)
			}
		}
	}

	if ft, _ := d.Get("filter_type").(string); ft == "custom" {
		if f, _ := d.Get("filter_formula").(string); f == "" {
			return fmt.Errorf("filter_formula is required when filter_type is custom")
		}
	}
	return nil
}

func itemTelemetryModFunc(d *schema.ResourceData, m interface{}, item *zabbix.Item) {
	item.Type = zabbix.TelemetryQueryCheck
	item.Delay = d.Get("delay").(string)

	q := &zabbix.TelemetryQuery{
		SignalType:        zabbix.FlexString(telemetrySignals[d.Get("signal_type").(string)]),
		Columns:           []zabbix.TelemetryColumn{},
		AggregatedColumns: []zabbix.TelemetryAggColumn{},
		Filter: zabbix.TelemetryQueryFilter{
			Conditions: []zabbix.TelemetryCondition{},
			EvalType:   zabbix.FlexString(telemetryEvalTypes[d.Get("filter_type").(string)]),
			Formula:    d.Get("filter_formula").(string),
		},
	}
	if mp := d.Get("metric_point_type").(string); mp != "" {
		q.MetricPointType = zabbix.FlexString(telemetryMetricPoints[mp])
	}

	for _, c := range d.Get("column").([]interface{}) {
		cm := c.(map[string]interface{})
		q.Columns = append(q.Columns, zabbix.TelemetryColumn{
			Column:       cm["name"].(string),
			AttributeKey: cm["attribute_key"].(string),
		})
	}
	for _, a := range d.Get("aggregated_column").([]interface{}) {
		am := a.(map[string]interface{})
		agg := zabbix.TelemetryAggColumn{
			Column:   am["column"].(string),
			Function: zabbix.FlexString(telemetryFunctions[am["function"].(string)]),
			Alias:    am["alias"].(string),
		}
		if p := am["percentile"].(string); p != "" {
			agg.Parameters = []string{p}
		}
		q.AggregatedColumns = append(q.AggregatedColumns, agg)
	}
	for _, c := range d.Get("condition").([]interface{}) {
		cm := c.(map[string]interface{})
		q.Filter.Conditions = append(q.Filter.Conditions, zabbix.TelemetryCondition{
			Column:       cm["column"].(string),
			AttributeKey: cm["attribute_key"].(string),
			Operator:     zabbix.FlexString(telemetryOperators[cm["operator"].(string)]),
			Value:        cm["value"].(string),
			FormulaID:    cm["formula_id"].(string),
		})
	}
	item.Query = q

	// unset means "let the server use its default"; the attributes are Computed
	// so the default it picks is read back without a diff
	for key, dst := range map[string]**string{
		"time_shift":     &item.TimeShift,
		"lookback_limit": &item.LookbackLimit,
		"granularity":    &item.Granularity,
	} {
		if v := d.Get(key).(string); v != "" {
			*dst = ptr(v)
		}
	}
}

func itemTelemetryReadFunc(d *schema.ResourceData, m interface{}, item *zabbix.Item) {
	d.Set("delay", item.Delay)
	d.Set("time_shift", derefOr(item.TimeShift, ""))
	d.Set("lookback_limit", derefOr(item.LookbackLimit, ""))
	d.Set("granularity", derefOr(item.Granularity, ""))

	q := item.Query
	if q == nil {
		return
	}
	d.Set("signal_type", telemetrySignalsRev[string(q.SignalType)])
	// the server reports "sum" for traces and logs too, where it is not allowed
	if q.SignalType == FlexMetrics {
		d.Set("metric_point_type", telemetryMetricPointsRev[string(q.MetricPointType)])
	} else {
		d.Set("metric_point_type", "")
	}

	cols := make([]interface{}, 0, len(q.Columns))
	for _, c := range q.Columns {
		cols = append(cols, map[string]interface{}{"name": c.Column, "attribute_key": c.AttributeKey})
	}
	d.Set("column", cols)

	aggs := make([]interface{}, 0, len(q.AggregatedColumns))
	for _, a := range q.AggregatedColumns {
		pct := ""
		if len(a.Parameters) > 0 {
			pct = a.Parameters[0]
		}
		aggs = append(aggs, map[string]interface{}{
			"function":   telemetryFunctionsRev[string(a.Function)],
			"column":     a.Column,
			"percentile": pct,
			"alias":      a.Alias,
		})
	}
	d.Set("aggregated_column", aggs)

	d.Set("filter_type", telemetryEvalTypesRev[string(q.Filter.EvalType)])
	d.Set("filter_formula", q.Filter.Formula)
	conds := make([]interface{}, 0, len(q.Filter.Conditions))
	for _, c := range q.Filter.Conditions {
		conds = append(conds, map[string]interface{}{
			"column":        c.Column,
			"attribute_key": c.AttributeKey,
			"operator":      telemetryOperatorsRev[string(c.Operator)],
			"value":         c.Value,
			"formula_id":    c.FormulaID,
		})
	}
	d.Set("condition", conds)
}
