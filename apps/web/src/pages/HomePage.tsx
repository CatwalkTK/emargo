import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import {
  ACCEPTED_FILE_TYPES,
  MAX_TEXT_LENGTH,
  SUPPORTED_FORMATS_LABEL,
  extractFileText,
  getFileFormatInfo,
} from "../lib/extractFileText";
import type { CheckModeId, CheckResponse, LlmProvider, ModeInfo } from "../types";

type InputMode = "paste" | "file";

export function HomePage() {
  const [modes, setModes] = useState<ModeInfo[]>([]);
  const [mode, setMode] = useState<CheckModeId>("customer_review");
  const [provider, setProvider] = useState<LlmProvider>("openai");
  const [inputMode, setInputMode] = useState<InputMode>("paste");
  const [text, setText] = useState("");
  const [memo, setMemo] = useState("");
  const [attachedFile, setAttachedFile] = useState<File | null>(null);
  const [fileFormatLabel, setFileFormatLabel] = useState<string | null>(null);
  const [fileLoading, setFileLoading] = useState(false);
  const [dragOver, setDragOver] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<CheckResponse | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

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

  const handleFile = useCallback(async (file: File) => {
    setError(null);
    setFileLoading(true);
    try {
      const extracted = await extractFileText(file);
      const formatInfo = getFileFormatInfo(file);
      setAttachedFile(file);
      setFileFormatLabel(formatInfo?.label ?? null);
      setText(extracted);
    } catch (e) {
      setAttachedFile(null);
      setFileFormatLabel(null);
      setText("");
      setError(e instanceof Error ? e.message : "ファイルの読み込みに失敗しました");
    } finally {
      setFileLoading(false);
    }
  }, []);

  const onFileInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) void handleFile(file);
    e.target.value = "";
  };

  const onDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file) void handleFile(file);
  };

  const clearFile = () => {
    setAttachedFile(null);
    setFileFormatLabel(null);
    setText("");
    setError(null);
  };

  const switchInputMode = (next: InputMode) => {
    setInputMode(next);
    setError(null);
    if (next === "paste") {
      setAttachedFile(null);
    }
  };

  const canSubmit = text.trim().length > 0 && !fileLoading;

  const copyRevised = () => {
    if (result?.revisedText) void navigator.clipboard.writeText(result.revisedText);
  };

  const recheck = () => {
    if (result?.revisedText) {
      setText(result.revisedText);
      setAttachedFile(null);
      setInputMode("paste");
      setResult(null);
      void runCheck();
    }
  };

  const startNewCheck = () => {
    setResult(null);
    setError(null);
    setText("");
    setAttachedFile(null);
    setFileFormatLabel(null);
    setMemo("");
    setInputMode("paste");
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
            <span className="label-like">入力方法</span>
            <div className="input-mode-tabs" role="tablist" aria-label="入力方法">
              <button
                type="button"
                role="tab"
                aria-selected={inputMode === "paste"}
                className={inputMode === "paste" ? "active" : ""}
                onClick={() => switchInputMode("paste")}
              >
                テキスト貼り付け
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={inputMode === "file"}
                className={inputMode === "file" ? "active" : ""}
                onClick={() => switchInputMode("file")}
              >
                ファイル添付（マルチフォーマット）
              </button>
            </div>
          </div>

          {inputMode === "paste" ? (
            <div className="row">
              <label htmlFor="text">チェックしたい文章</label>
              <textarea
                id="text"
                placeholder="文章を貼り付けてください（最大10,000文字）"
                value={text}
                maxLength={MAX_TEXT_LENGTH}
                onChange={(e) => setText(e.target.value)}
              />
              <p className="meta">
                {text.length} / {MAX_TEXT_LENGTH.toLocaleString()} 文字
              </p>
            </div>
          ) : (
            <>
              <div className="row">
                <label htmlFor="file-input">ファイル</label>
                <div
                  className={`file-dropzone${dragOver ? " drag-over" : ""}`}
                  onDragOver={(e) => {
                    e.preventDefault();
                    setDragOver(true);
                  }}
                  onDragLeave={() => setDragOver(false)}
                  onDrop={onDrop}
                >
                  <input
                    ref={fileInputRef}
                    id="file-input"
                    type="file"
                    accept={ACCEPTED_FILE_TYPES}
                    className="file-input-hidden"
                    onChange={onFileInputChange}
                  />
                  {fileLoading ? (
                    <p>ファイルを読み込み中…</p>
                  ) : attachedFile ? (
                    <>
                      <p className="file-name">
                        {attachedFile.name}
                        {fileFormatLabel && (
                          <span className="format-badge">{fileFormatLabel}</span>
                        )}
                      </p>
                      <p className="meta">
                        {(attachedFile.size / 1024).toFixed(1)} KB · {text.length} /{" "}
                        {MAX_TEXT_LENGTH.toLocaleString()} 文字
                      </p>
                      <div className="file-dropzone-actions">
                        <button
                          type="button"
                          className="secondary"
                          onClick={() => fileInputRef.current?.click()}
                        >
                          別のファイルを選ぶ
                        </button>
                        <button type="button" className="secondary" onClick={clearFile}>
                          クリア
                        </button>
                      </div>
                    </>
                  ) : (
                    <>
                      <p>ここにファイルをドロップ</p>
                      <p className="meta">または</p>
                      <button
                        type="button"
                        className="secondary"
                        onClick={() => fileInputRef.current?.click()}
                      >
                        ファイルを選択
                      </button>
                      <p className="meta file-hint">
                        マルチフォーマット対応: {SUPPORTED_FORMATS_LABEL}
                        <br />
                        最大5MB · 抽出後10,000文字までチェック可能
                        <br />
                        古い .doc / .ppt は .docx / .pptx に変換してください
                      </p>
                    </>
                  )}
                </div>
              </div>

              {text.trim() && (
                <div className="row">
                  <label htmlFor="text-from-file">抽出した文章（編集可）</label>
                  <textarea
                    id="text-from-file"
                    value={text}
                    maxLength={MAX_TEXT_LENGTH}
                    onChange={(e) => setText(e.target.value)}
                  />
                  <p className="meta">
                    {text.length} / {MAX_TEXT_LENGTH.toLocaleString()} 文字
                  </p>
                </div>
              )}
            </>
          )}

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
            disabled={loading || !canSubmit}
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
            <button type="button" className="secondary" onClick={startNewCheck}>
              新しい文章をチェック
            </button>
          </div>
        </section>
      )}
    </main>
  );
}
