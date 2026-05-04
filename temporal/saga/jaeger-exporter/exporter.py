import os
import json
import time
import requests

JAEGER_QUERY_URL = os.environ.get("JAEGER_QUERY_URL", "http://jaeger:16686")
SERVICES = os.environ.get("SERVICES", "orders-service,inventory-service,payments-service").split(",")
OUTPUT_FILE = os.environ.get("OUTPUT_FILE", "/output/all_traces_otlp.json")
LOOKBACK = os.environ.get("LOOKBACK", "1h")
LIMIT = int(os.environ.get("LIMIT", "10000"))


def fetch_traces(service):
    url = f"{JAEGER_QUERY_URL}/api/traces?service={service}&lookback={LOOKBACK}&limit={LIMIT}"
    try:
        resp = requests.get(url, timeout=30)
        resp.raise_for_status()
        return resp.json().get("data", [])
    except Exception as e:
        print(f"Error fetching traces for {service}: {e}")
        return []


def main():
    print("Waiting 10s for traces to flush...")
    time.sleep(10)

    all_traces = []
    for service in SERVICES:
        service = service.strip()
        print(f"Fetching traces for {service}...")
        traces = fetch_traces(service)
        print(f"  Found {len(traces)} traces")
        all_traces.extend(traces)

    # Deduplicate by traceID
    seen = set()
    unique_traces = []
    for trace in all_traces:
        tid = trace.get("traceID", "")
        if tid not in seen:
            seen.add(tid)
            unique_traces.append(trace)

    print(f"Total unique traces: {len(unique_traces)}")

    os.makedirs(os.path.dirname(OUTPUT_FILE), exist_ok=True)
    with open(OUTPUT_FILE, "w") as f:
        json.dump({"data": unique_traces}, f, indent=2)

    print(f"Traces exported to {OUTPUT_FILE}")


if __name__ == "__main__":
    main()
