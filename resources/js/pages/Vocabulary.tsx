import { Head, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Layout, type Phrase } from '../components/Layout';
import { TranslationStatus } from '../components/TranslationStatus';
import { useTranslator } from '../hooks/useTranslator';

type Entry = { id: number; phrase: Phrase };
type CustomEntry = { id: number; text: string; meaning: string | null; source_url: string | null };

function csrfToken() {
    const cookie = document.cookie.split('; ').find((item) => item.startsWith('XSRF-TOKEN='));
    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

export default function Vocabulary({ entries, customEntries }: { entries: Entry[]; customEntries: CustomEntry[] }) {
    const [revealed, setRevealed] = useState<string[]>([]);
    const [hidden, setHidden] = useState<number[]>([]);
    const [translations, setTranslations] = useState<Record<number, string>>({});
    const [failed, setFailed] = useState(false);
    const [retry, setRetry] = useState(0);
    const [editing, setEditing] = useState<number | null>(null);
    const [draft, setDraft] = useState('');
    const attempted = useRef(new Set<number>());
    const translator = useTranslator(true);
    const toggle = (id: string) =>
        setRevealed((current) => (current.includes(id) ? current.filter((item) => item !== id) : [...current, id]));
    const total = entries.length + customEntries.length;
    const needsTranslation = customEntries.some((entry) => !entry.meaning && !translations[entry.id]);

    useEffect(() => {
        if (!translator.session) return;
        let cancelled = false;
        async function translateMissing() {
            for (const entry of customEntries) {
                if (cancelled) break;
                if (entry.meaning || attempted.current.has(entry.id)) continue;
                attempted.current.add(entry.id);
                try {
                    const meaning = (await translator.session!.translate(entry.text)).trim();
                    if (!meaning) throw new Error('Empty translation');
                    if (cancelled) break;
                    const response = await fetch(`/captures/${entry.id}/translation`, {
                        method: 'POST',
                        headers: {
                            'Content-Type': 'application/json',
                            Accept: 'application/json',
                            'X-XSRF-TOKEN': csrfToken(),
                        },
                        body: JSON.stringify({ meaning }),
                    });
                    if (!response.ok) throw new Error('Unable to save translation');
                    const result = (await response.json()) as { meaning: string | null };
                    if (!cancelled && result.meaning)
                        setTranslations((current) => ({ ...current, [entry.id]: result.meaning! }));
                } catch {
                    if (!cancelled) setFailed(true);
                }
            }
        }
        void translateMissing();
        return () => {
            cancelled = true;
        };
    }, [translator.session, customEntries, retry]);

    function retryTranslations() {
        attempted.current = new Set(Object.keys(translations).map(Number));
        setFailed(false);
        setRetry((current) => current + 1);
    }

    return (
        <Layout>
            <Head title="単語帳" />
            <main className="wrap vocab-page">
                <div className="page-heading">
                    <h1>単語帳</h1>
                    <span className="entry-count">{total}件</span>
                </div>
                {needsTranslation && <TranslationStatus translator={translator} />}
                {needsTranslation && translator.status === 'ready' && !failed && (
                    <p className="translation-progress" role="status">
                        意味を翻訳中…
                    </p>
                )}
                {failed && (
                    <div className="translation-status" role="status">
                        一部の翻訳ができませんでした。{' '}
                        <button type="button" onClick={retryTranslations}>
                            再試行
                        </button>
                    </div>
                )}
                {total === 0 ? (
                    <div className="empty">
                        <p>保存したフレーズはまだありません。</p>
                        <Link href="/">記事を探す</Link>
                    </div>
                ) : (
                    <div className="vocab-grid">
                        {customEntries.map((entry) => {
                            const meaning = entry.meaning || translations[entry.id];
                            const isHidden = hidden.includes(entry.id);
                            return (
                                <article key={`custom-${entry.id}`} className="vocab-card">
                                    <h2>{entry.text}</h2>
                                    {editing === entry.id ? (
                                        <form
                                            className="meaning-edit"
                                            onSubmit={(event) => {
                                                event.preventDefault();
                                                router.patch(
                                                    `/captures/${entry.id}`,
                                                    { meaning: draft },
                                                    { preserveScroll: true, onSuccess: () => setEditing(null) },
                                                );
                                            }}
                                        >
                                            <label htmlFor={`meaning-${entry.id}`}>意味・メモ</label>
                                            <textarea
                                                id={`meaning-${entry.id}`}
                                                value={draft}
                                                required
                                                maxLength={1000}
                                                onChange={(event) => setDraft(event.target.value)}
                                            />
                                            <div>
                                                <button type="submit">保存</button>
                                                <button type="button" onClick={() => setEditing(null)}>
                                                    キャンセル
                                                </button>
                                            </div>
                                        </form>
                                    ) : (
                                        <div className="answer">
                                            {!isHidden && (
                                                <strong>
                                                    {meaning ||
                                                        (translator.status === 'ready' && !failed
                                                            ? '翻訳中…'
                                                            : '意味はまだありません')}
                                                </strong>
                                            )}
                                        </div>
                                    )}
                                    {entry.source_url && (
                                        <p className="source-link">
                                            <a href={entry.source_url} target="_blank" rel="noreferrer">
                                                元のページを開く ↗
                                            </a>
                                        </p>
                                    )}
                                    <div className="vocab-actions">
                                        <button
                                            type="button"
                                            onClick={() =>
                                                setHidden((current) =>
                                                    current.includes(entry.id)
                                                        ? current.filter((item) => item !== entry.id)
                                                        : [...current, entry.id],
                                                )
                                            }
                                        >
                                            {isHidden ? '意味を見る' : '意味を隠す'}
                                        </button>
                                        <div className="vocab-secondary">
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setDraft(meaning || '');
                                                    setEditing(entry.id);
                                                }}
                                            >
                                                編集
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    router.delete(`/captures/${entry.id}`, { preserveScroll: true })
                                                }
                                            >
                                                削除
                                            </button>
                                        </div>
                                    </div>
                                </article>
                            );
                        })}
                        {entries.map(({ id, phrase }) => {
                            const key = `preset-${id}`;
                            return (
                                <article key={key} className="vocab-card">
                                    <span className="category-label">{phrase.category}</span>
                                    <h2>{phrase.english}</h2>
                                    <div className="answer">
                                        {revealed.includes(key) && (
                                            <>
                                                <strong>{phrase.meaning}</strong>
                                                <p>{phrase.note}</p>
                                            </>
                                        )}
                                    </div>
                                    <div className="vocab-actions">
                                        <button type="button" onClick={() => toggle(key)}>
                                            {revealed.includes(key) ? '答えを隠す' : '答えを見る'}
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => router.delete(`/vocabulary/${id}`, { preserveScroll: true })}
                                        >
                                            削除
                                        </button>
                                    </div>
                                </article>
                            );
                        })}
                    </div>
                )}
            </main>
        </Layout>
    );
}
