import type { Health } from "@sparmetric/api-client";
import { useEffect, useState } from "react";
import { api } from "./api";

type State =
  | { kind: "loading" }
  | { kind: "loaded"; health: Health }
  | { kind: "unreachable" };

export function App() {
  const [state, setState] = useState<State>({ kind: "loading" });

  useEffect(() => {
    let cancelled = false;
    api
      .GET("/health")
      .then(({ data, error }) => {
        if (cancelled) return;
        const health = data ?? error;
        setState(health ? { kind: "loaded", health } : { kind: "unreachable" });
      })
      .catch(() => {
        if (!cancelled) setState({ kind: "unreachable" });
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <main>
      <h1>SparMetric</h1>
      <p className="tagline">Boxing club platform with video-based progress reports.</p>
      <section aria-live="polite" className="status">
        <h2>System status</h2>
        <StatusRows state={state} />
      </section>
    </main>
  );
}

function StatusRows({ state }: { state: State }) {
  if (state.kind === "loading") return <p>Checking…</p>;
  if (state.kind === "unreachable") {
    return (
      <dl>
        <Row label="API" ok={false} text="unreachable" />
      </dl>
    );
  }
  const { health } = state;
  const dbOk = health.checks.database === "ok";
  return (
    <dl>
      <Row label="API" ok={health.status === "ok"} text={health.status} />
      <Row label="Database" ok={dbOk} text={health.checks.database} />
      <Row label="Version" text={health.version} />
    </dl>
  );
}

function Row({ label, text, ok }: { label: string; text: string; ok?: boolean }) {
  const cls = ok === undefined ? undefined : ok ? "ok" : "bad";
  return (
    <div className="row">
      <dt>{label}</dt>
      <dd className={cls} data-testid={`status-${label.toLowerCase()}`}>
        {text}
      </dd>
    </div>
  );
}
