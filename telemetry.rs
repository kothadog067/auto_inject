use chrono::{Utc};
// use http::{HeaderMap, HeaderValue, Method, Request, Response, Uri};
use reqwest;
use serde::{Deserialize, Serialize};
use std::sync::atomic::{AtomicU64, Ordering};
use uuid;

use crate::config::Config;
use once_cell::sync::Lazy;
use ddtelemetry::build_host;
use ddtelemetry::data::Host;
use log::debug;

static SEQ_ID: AtomicU64 = AtomicU64::new(1);
static RUNTIME_ID: Lazy<String> = Lazy::new(|| uuid::Uuid::new_v4().to_string());


#[derive(Debug, Serialize, Deserialize)]
struct TelemetryRequest {
    #[serde(rename = "api_version")]
    api_version: String,
    #[serde(rename = "request_type")]
    request_type: String,
    #[serde(rename = "tracer_time")]
    tracer_time: i64,
    #[serde(rename = "runtime_id")]
    runtime_id: String,
    #[serde(rename = "seq_id")]
    seq_id: u64,
    #[serde(rename = "application")]
    application: Application,
    #[serde(rename = "host")]
    host: Host,
    #[serde(rename = "payload")]
    payload: serde_json::Value, // Using serde_json::Value for flexible payload type
    #[serde(rename = "debug", default, skip_serializing_if = "Option::is_none")]
    debug: Option<bool>,
}

impl TelemetryRequest {
    fn new(request_type: String, payload: serde_json::Value) -> TelemetryRequest {
        let seq_id = SEQ_ID.fetch_add(1, Ordering::Release);
        let current_time_utc = Utc::now();
        let current_timestamp = current_time_utc.timestamp();
        let host = build_host();

        TelemetryRequest {
            api_version: "v1".to_string(),
            request_type,
            tracer_time: current_timestamp,
            runtime_id: RUNTIME_ID.clone(),
            seq_id,
            application: Application {
                service_name: "service".to_string(),
                env: "env".to_string(),
                service_version: Option::from("version".to_string()),
                tracer_version: "2.6.0".to_string(),
                language_name: "python".to_string(),
                language_version: "3.8.0".to_string(),
            },
            host: host,
            payload: payload,
            debug: Option::from(false),
        }
    }
}

#[derive(Debug, Serialize, Deserialize)]
struct Application {
    #[serde(rename = "service_name")]
    service_name: String,
    env: String,
    #[serde(
        rename = "service_version",
        default,
        skip_serializing_if = "Option::is_none"
    )]
    service_version: Option<String>,
    #[serde(rename = "tracer_version")]
    tracer_version: String,
    #[serde(rename = "language_name")]
    language_name: String,
    #[serde(rename = "language_version")]
    language_version: String,
}

#[derive(Debug, Serialize, Deserialize)]
struct TelemetryRequestMetrics {
    #[serde(rename = "namespace")]
    namespace: String,
    #[serde(rename = "lib_language")]
    lib_language: String,
    #[serde(rename = "lib_version")]
    lib_version: String,
    series: Vec<Series>,
}

#[derive(Debug, Serialize, Deserialize)]
struct Series {
    metric: String,
    points: Vec<[f64; 2]>,
    r#type: String,
    tags: Vec<String>,
    #[serde(default)]
    common: bool,
}

struct Metric {
    name: String,
    kind: String,
    value: f64,
    ts: i64,
    tags: Vec<String>,
    common: bool,
}

impl Metric {
    fn new(name: String, kind: String, value: f64, tags: Vec<String>, common: bool) -> Metric {
        let current_time_utc = Utc::now();
        let current_timestamp = current_time_utc.timestamp();
        Metric {
            name: name,
            kind: kind,
            value: value,
            ts: current_timestamp,
            tags: tags,
            common: common,
        }
    }
}

fn new_metric_request(metric: Metric) -> TelemetryRequest {
    TelemetryRequest::new(
        "generate-metrics".to_string(),
        serde_json::json!({
            "namespace": "tracers",
            "lib_language": "python",
            "lib_version": "2.6.0",
            "series": [
                {
                    "metric": metric.name,
                    "points": [[metric.ts, metric.value]],
                    "type": metric.kind,
                    "tags": metric.tags,
                    "common": metric.common,
                }
            ]
        }),
    )
}

pub fn send_metric(config: &Config, name: String) {
    let metric = Metric::new(
        name,
        "count".to_string(),
        1.0,
        vec![],
        true,
    );

    let metric_request = new_metric_request(metric);
    debug!("Sending metric request: {:?}", metric_request);

    reqwest::blocking::Client::new()
        .post("http://localhost:8126/telemetry/proxy/api/v2/apmtelemetry")
        .json(&metric_request)
        .send()
        .unwrap();
}
