import { Link } from "react-router-dom";

export function LegalPage() {
  return (
    <main>
      <div className="card">
        <h1>注意事項・免責</h1>
        <p>
          本サービスは、文章の提出前チェックを支援するAIツールです。
          法的判断、契約判断、事実確認を完全に代替するものではありません。
        </p>
        <p>
          重要な契約、法務、医療、金融、行政判断に関する文書は、必ず専門家または責任者が確認してください。
        </p>
        <p>
          機密情報、個人情報、パスワード、APIキーなどは入力しないでください。
          無料版では入力文章を学習利用せず、本文は原則保存しません。
        </p>
        <p>
          <Link to="/">トップに戻る</Link>
        </p>
      </div>
    </main>
  );
}
