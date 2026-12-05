import { Head, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Layout, type User } from '../components/Layout';
import { TranslationStatus } from '../components/TranslationStatus';
import { useTranslator } from '../hooks/useTranslator';

const DRAFT_KEY = 'everyday-english-capture';
type CaptureDraft = { text: string; meaning: string; source_url: string };
const emptyDraft: CaptureDraft = { text: '', meaning: '', source_url: '' };

export default function Capture() {
    const { user } = usePage<{ user: User | null }>().props;
    const form = useForm<CaptureDraft>(emptyDraft);
    const { setData } = form;
    const [loaded, setLoaded] = useState(false);
    const [translating, setTranslating] = useState(false);
    const [translationFailed, setTranslationFailed] = useState(false);
    const editedMeaning = useRef(false);
    const autoMeaning = useRef('');
    const translator = useTranslator(true);

    useEffect(() => {
        let cancelled = false;
        Promise.resolve()
            .then(() => {
                if (cancelled) return;
                const fragment = new URLSearchParams(window.location.hash.slice(1));
                const selected = fragment.get('text');
                if (selected !== null) {
                    const draft = { text: selected, meaning: '', source_url: fragment.get('source_url') ?? '' };
                    sessionStorage.setItem(DRAFT_KEY, JSON.stringify(draft));
                    setData(draft);
                    history.replaceState(history.state, '', window.location.pathname + window.location.search);
                } else {
                    try {
                        const saved = sessionStorage.getItem(DRAFT_KEY);
                        if (saved) {
                            const draft = JSON.parse(saved) as Partial<CaptureDraft>;
                            setData({
                                text: draft.text ?? '',
                                meaning: draft.meaning ?? '',
                                source_url: draft.source_url ?? '',
                            });
                        }
                    } catch {
                        sessionStorage.removeItem(DRAFT_KEY);
                    }
                }
                setLoaded(true);
            })
            .catch(() => {
                console.error('保存する内容を読み込めませんでした。');
                if (!cancelled) setLoaded(true);
            });
        return () => {
            cancelled = true;
        };
    }, [setData]);

    useEffect(() => {
        if (loaded) sessionStorage.setItem(DRAFT_KEY, JSON.stringify(form.data));
    }, [loaded, form.data]);

    useEffect(() => {
        if (
            !loaded ||
            !user ||
            !translator.session ||
            !form.data.text.trim() ||
            form.data.meaning ||
            editedMeaning.current
        )
            return;
        let cancelled = false;
        const text = form.data.text;
        setTranslationFailed(false);
        setTranslating(true);
        const timeout = window.setTimeout(() => {
            translator
                .session!.translate(text)
                .then((meaning) => {
                    if (cancelled || editedMeaning.current || !meaning.trim()) return;
                    autoMeaning.current = meaning.trim();
                    setTranslating(false);
                    setData((previous) =>
                        previous.text === text && !previous.meaning
                            ? { ...previous, meaning: meaning.trim() }
                            : previous,
                    );
                })
                .catch(() => {
                    if (!cancelled) setTranslationFailed(true);
                })
                .finally(() => {
                    if (!cancelled) setTranslating(false);
                });
        }, 400);
        return () => {
            cancelled = true;
            window.clearTimeout(timeout);
        };
    }, [loaded, user, translator.session, form.data.text, form.data.meaning, setData]);

    function changeText(text: string) {
        setTranslating(false);
        setTranslationFailed(false);
        form.setData((previous) => ({
            ...previous,
            text,
            meaning: previous.meaning === autoMeaning.current ? '' : previous.meaning,
        }));
        autoMeaning.current = '';
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/capture', {
            onSuccess: (page) => {
                if (page.component === 'Vocabulary') sessionStorage.removeItem(DRAFT_KEY);
            },
        });
    }

    return (
        <Layout>
            <Head title="単語帳に保存" />
            <main className="auth-wrap capture-wrap">
                <h1>単語帳に保存</h1>
                {!loaded ? null : !user ? (
                    <div className="capture-login">
                        <p>保存するにはログインが必要です。</p>
                        {form.data.text && <p className="capture-preview">{form.data.text}</p>}
                        <a className="primary-button" href="/capture/form">
                            ログインして保存
                        </a>
                    </div>
                ) : (
                    <form onSubmit={submit} className="auth-form">
                        <label htmlFor="text">単語・フレーズ</label>
                        <textarea
                            id="text"
                            required
                            maxLength={500}
                            rows={3}
                            value={form.data.text}
                            onChange={(event) => changeText(event.target.value)}
                        />
                        {form.errors.text && <p className="error">{form.errors.text}</p>}
                        <label htmlFor="meaning">意味・メモ（任意）</label>
                        <TranslationStatus translator={translator} />
                        {translating && (
                            <p className="translation-progress" role="status">
                                翻訳中…
                            </p>
                        )}
                        {translationFailed && (
                            <p className="translation-progress">翻訳できませんでした。意味は手入力できます。</p>
                        )}
                        <textarea
                            id="meaning"
                            maxLength={1000}
                            rows={3}
                            value={form.data.meaning}
                            onChange={(event) => {
                                editedMeaning.current = true;
                                setTranslating(false);
                                form.setData('meaning', event.target.value);
                            }}
                        />
                        {form.errors.meaning && <p className="error">{form.errors.meaning}</p>}
                        <label htmlFor="source_url">元のページ（任意）</label>
                        <input
                            id="source_url"
                            type="url"
                            maxLength={2048}
                            value={form.data.source_url}
                            onChange={(event) => form.setData('source_url', event.target.value)}
                        />
                        {form.errors.source_url && <p className="error">{form.errors.source_url}</p>}
                        <button className="primary-button" disabled={form.processing}>
                            保存
                        </button>
                    </form>
                )}
            </main>
        </Layout>
    );
}
