import { useState, useRef } from "react";

export default function CommandTerminal() {
  const [cmd, setCmd] = useState("");
  const [out, setOut] = useState("");
  const [loading, setLoading] = useState(false);
  const pollRef = useRef(null);

  const run = async () => {
    if (!cmd.trim()) return;
    setOut("");
    setLoading(true);

    // 1) run isteği
    const r = await fetch("/api/terminal/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ command: cmd, timeout_ms: 5000 }),
    });
    const { id } = await r.json();

    // 2) poll
    const poll = async () => {
      const res = await fetch(`/api/terminal/${id}`);
      const data = await res.json();
      if (["ok", "runtime_error", "timeout", "blocked"].includes(data.status)) {
        setLoading(false);
        const prefix = data.status === "ok" ? "" : `(${data.status})\n`;
        setOut(prefix + (data.stdout || data.stderr || ""));
        clearInterval(pollRef.current);
      }
    };
    pollRef.current = setInterval(poll, 600);
  };

  return (
    <div className="p-4 max-w-3xl mx-auto">
      <div className="flex gap-2">
        <input
          className="flex-1 border rounded px-3 py-2 font-mono"
          placeholder="örn: ls -la /,  echo hello"
          value={cmd}
          onChange={(e) => setCmd(e.target.value)}
          onKeyDown={(e) => e.key === "Enter" && run()}
        />
        <button className="px-4 py-2 rounded bg-black text-white" onClick={run} disabled={loading}>
          {loading ? "Çalışıyor..." : "Çalıştır"}
        </button>
      </div>

      <div className="mt-4 bg-neutral-900 text-neutral-100 p-3 rounded min-h-[220px] font-mono whitespace-pre-wrap">
        {out || (loading ? "Bekleniyor..." : "Çıktı burada görünecek")}
      </div>
    </div>
  );
}
