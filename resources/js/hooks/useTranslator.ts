import { useCallback, useEffect, useRef, useState } from 'react';

type TranslationSession = { translate: (text: string) => Promise<string>; destroy: () => void };
type DownloadEvent = Event & { loaded: number };
type TranslationAPI = {
    availability: (options: {
        sourceLanguage: string;
        targetLanguage: string;
    }) => Promise<'available' | 'downloadable' | 'downloading' | 'unavailable'>;
    create: (options: {
        sourceLanguage: string;
        targetLanguage: string;
        monitor?: (monitor: EventTarget) => void;
    }) => Promise<TranslationSession>;
};

type TranslationStatus = 'checking' | 'setup' | 'downloading' | 'ready' | 'unavailable' | 'error';
const languagePair = { sourceLanguage: 'en', targetLanguage: 'ja' };

export function useTranslator(enabled: boolean) {
    const [status, setStatus] = useState<TranslationStatus>(() =>
        typeof window !== 'undefined' && !(window as Window & { Translator?: TranslationAPI }).Translator
            ? 'unavailable'
            : 'checking',
    );
    const [session, setSession] = useState<TranslationSession | null>(null);
    const [progress, setProgress] = useState<number | null>(null);
    const mounted = useRef(false);
    const sessionRef = useRef<TranslationSession | null>(null);

    const start = useCallback(() => {
        const api = (window as Window & { Translator?: TranslationAPI }).Translator;
        if (!api) {
            setStatus('unavailable');
            return;
        }
        setStatus('downloading');
        setProgress(null);
        api.create({
            ...languagePair,
            monitor(monitor) {
                monitor.addEventListener('downloadprogress', (event) => {
                    if (mounted.current) setProgress(Math.round((event as DownloadEvent).loaded * 100));
                });
            },
        })
            .then((translator) => {
                if (!mounted.current) {
                    translator.destroy();
                    return;
                }
                sessionRef.current = translator;
                setSession(translator);
                setStatus('ready');
            })
            .catch(() => {
                if (mounted.current) setStatus('error');
            });
    }, []);

    useEffect(() => {
        if (!enabled) return;
        mounted.current = true;
        const api = (window as Window & { Translator?: TranslationAPI }).Translator;
        if (api) {
            api.availability(languagePair)
                .then((availability) => {
                    if (!mounted.current) return;
                    if (availability === 'available') start();
                    else if (availability === 'unavailable') setStatus('unavailable');
                    else setStatus('setup');
                })
                .catch(() => {
                    if (mounted.current) setStatus('error');
                });
        }
        return () => {
            mounted.current = false;
            sessionRef.current?.destroy();
            sessionRef.current = null;
        };
    }, [enabled, start]);

    return { status, session, progress, start };
}
