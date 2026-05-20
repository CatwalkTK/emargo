import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import type { CheckModeId, CheckResponse, LlmProvider, ModeInfo } from "../types";

export function HomePage() {
  const [modes, setModes] = useState<ModeInfo[]>([]);
  const [mode, setMode] = useState<CheckModeId>("customer_review");
  const [provider, setProvider] = useState<LlmProvider>("openai");
  const [text, setText] = useState("");
  const [memo, setMemo] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<CheckResponse | null>(null);

  useEffect(() => {
    fetch("/api/modes")
      .then((r) => r.json())
      .then((data: { modes: ModeInfo[] }) => {
        setModes(data.modes);
        if (data.modes[0]) setMode(data.modes[0].id);
      })
      .catch(() => setError("モード一覧の取得に失敗しました"));
  }, []);

  const runCheck = useCallback(async () => {
    setError(null);
    setLoading(true);
    try {
      const res = await fetch("/api/check", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ mode, text, memo: memo || undefined, provider }),
      });
      const data: unknown = await res.json();
      if (!res.ok) {
        const err = data as { error?: string };
        setError(err.error ?? "チェックに失敗しました");
        return;
      }
      setResult(data as CheckResponse);
    } catch {
      setError("通信エラーが発生しました");
    } finally {
      setLoading(false);
    }
  }, [mode, text, memo, provider]);

  const copyRevised = () => {
    if (result?.revisedText) void navigator.clipboard.writeText(result.revisedText);
  };

  const recheck = () => {
    if (result?.revisedText) {
      setText(result.revisedText);
      setResult(null);
      void runCheck();
    }
  };

  return (
    <main>
      <header style={{ marginBottom: "1.5rem" }}>
        <h1>社長に怒られる前チェッカー</h1>
        <p className="tagline">その文章、社長に見せる前にAIに怒られよう。</p>
        <p className="notice">
          提案書、メール、議事録、報告書を提出する前に、AIが危険な表現・根拠不足・機密情報・AIっぽさをチェックします。{" "}
          <Link to="/legal">注意事項</Link>
        </p>
      </header>

      {!result ? (
        <section className="card">
          <div className="row two">
            <div>
              <label htmlFor="mode">チェックモード</label>
              <select
                id="mode"
                value={mode}
                onChange={(e) => setMode(e.target.value as CheckModeId)}
              >
                {modes.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
              </select>
            </div>
            <div>
              <label htmlFor="provider">LLM</label>
              <select
                id="provider"
                value={provider}
                onChange={(e) => setProvider(e.target.value as LlmProvider)}
              >
                <option value="openai">OpenAI</option>
                <option value="claude">Claude</option>
              </select>
            </div>
          </div>

          <div className="row">
            <label htmlFor="text">チェックしたい文章</label>
            <textarea
              id="text"
              placeholder="文章を貼り付けてください（最大10,000文字）"
              value={text}
              maxLength={10000}
              onChange={(e) => setText(e.target.value)}
            />
            <p className="meta">{text.length} / 10,000 文字</p>
          </div>

          <div className="row">
            <label htmlFor="memo">任意メモ（提出先・用途など）</label>
            <input
              id="memo"
              type="text"
              value={memo}
              onChange={(e) => setMemo(e.target.value)}
            />
          </div>

          {error && <p className="error">{error}</p>}

          <button
            type="button"
            className="primary"
            disabled={loading || !text.trim()}
            onClick={() => void runCheck()}
          >
            {loading ? "チェック中…" : "怒られる前にチェックする"}
          </button>

          <p className="notice">
            ※機密情報や個人情報の入力にはご注意ください。本文は原則保存しません。
          </p>
        </section>
      ) : (
        <section className="card">
          <h2>チェック結果</h2>
          <div className="score-panel">
            <div>
              <p className="meta">総合安全度</p>
              <p className="score">{result.score}点</p>
            </div>
            <span className="judgement">{result.judgement}</span>
            <span className="meta">
              LLM: {result.provider}
              {result.meta ? ` · ${Math.round(result.meta.durationMs / 1000)}秒` : ""}
            </span>
          </div>

          <h3>主なリスク</h3>
          <ul>
            {result.summary.map((s) => (
              <li key={s}>{s}</li>
            ))}
          </ul>

          <h3>問題箇所一覧</h3>
          {result.issues.length === 0 ? (
            <p>重大な問題は検出されませんでした。</p>
          ) : (
            result.issues.map((issue) => (
              <article key={issue.id} className="issue">
                <p>
                  <span className={`severity ${issue.severity}`}>{issue.severity}</span>
                  <strong>{issue.riskType}</strong>
                </p>
                <p>「{issue.original}」</p>
                <p>{issue.reason}</p>
                <p>
                  <strong>修正案:</strong> {issue.suggestion}
                </p>
              </article>
            ))
          )}

          <h3>修正版文章</h3>
          <textarea readOnly value={result.revisedText} rows={12} />

          {result.notes.length > 0 && (
            <>
              <h3>確認事項</h3>
              <ul>
                {result.notes.map((n) => (
                  <li key={n}>{n}</li>
                ))}
              </ul>
            </>
          )}

          <div className="actions">
            <button type="button" className="secondary" onClick={copyRevised}>
              修正版をコピー
            </button>
            <button type="button" className="secondary" onClick={() => void recheck()}>
              再チェック
            </button>
            <button
              type="button"
              className="secondary"
              onClick={() => {
                setResult(null);
                setError(null);
              }}
            >
              新しい文章をチェック
            </button>
          </div>
        </section>
      )}
    </main>
  );
}
