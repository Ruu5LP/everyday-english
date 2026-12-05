import { useTranslator } from '../hooks/useTranslator';

type Props = { translator: ReturnType<typeof useTranslator> };
export function TranslationStatus({ translator }: Props) {
    if (translator.status === 'setup') {
        return (
            <div className="translation-status">
                <span>英日翻訳を使うには、Chromeに翻訳データを準備します。</span>{' '}
                <button type="button" onClick={translator.start}>
                    翻訳を準備
                </button>
            </div>
        );
    }
    if (translator.status === 'downloading') {
        return (
            <p className="translation-status" role="status">
                翻訳を準備中{translator.progress !== null ? `（${translator.progress}%）` : '…'}
            </p>
        );
    }
    if (translator.status === 'unavailable') {
        return <p className="translation-status">自動翻訳はパソコン版Chromeで利用できます。意味は手入力できます。</p>;
    }
    if (translator.status === 'error') {
        return (
            <div className="translation-status" role="status">
                翻訳を準備できませんでした。{' '}
                <button type="button" onClick={translator.start}>
                    再試行
                </button>
            </div>
        );
    }
    return null;
}
