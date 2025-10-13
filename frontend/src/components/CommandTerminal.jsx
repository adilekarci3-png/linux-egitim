import { useState, useRef } from "react";

export default function CommandTerminal() {
  const [cmd, setCmd] = useState("");
  const [out, setOut] = useState("");
  const [loading, setLoading] = useState(false);
  const pollRef = useRef(null);

  const run = async () => {
    if (!cmd.trim()) return;
    setOut(""); setLoading(true);

    const r = await fetch("/api/terminal/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ command: cmd, timeout_ms: 5000 }),
    });
    const { id } = await r.json();

    const poll = async () => {
      const res = await fetch(`/api/terminal/${id}`);
      const data = await res.json();
      if (["ok","runtime_error","timeout","blocked"].includes(data.status)) {
        setLoading(false);
        const prefix = data.status === "ok" ? "" : `(${data.status})\n`;
        setOut(prefix + (data.stdout || data.stderr || ""));
        clearInterval(pollRef.current);
      }
    };
    pollRef.current = setInterval(poll, 600);
  };

  return (
    <div style={{ maxWidth: 900, margin: "24px auto", padding: 16 }}>
      <h1 style={{ fontSize: 22, marginBottom: 12 }}>Linux Terminal</h1>
      <div style={{ display: "flex", gap: 8 }}>
        <input
          style={{ flex: 1, padding: 10, fontFamily: "monospace" }}
          placeholder='örn: echo "Merhaba" && uname -s'
          value={cmd}
          onChange={(e) => setCmd(e.target.value)}
          onKeyDown={(e) => e.key === "Enter" && run()}
        />
        <button onClick={run} disabled={loading} style={{ padding: "10px 16px" }}>
          {loading ? "Çalışıyor..." : "Çalıştır"}
        </button>
      </div>
      <div style={{
        marginTop: 12, background: "#111", color: "#eee",
        padding: 12, minHeight: 220, borderRadius: 8,
        whiteSpace: "pre-wrap", fontFamily: "monospace",
      }}>
        {out || (loading ? "Bekleniyor..." : "Çıktı burada görünecek")}
      </div>
    </div>
  );
}
