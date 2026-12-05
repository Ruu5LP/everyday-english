// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vite-plus/test';
import Vocabulary from '../../resources/js/pages/Vocabulary';

const translator = vi.hoisted(() => ({ translate: vi.fn<(text: string) => Promise<string>>() }));

vi.mock('@inertiajs/react', () => ({ Head: () => null, Link: () => null, router: {} }));
vi.mock('../../resources/js/components/Layout', () => ({
    Layout: ({ children }: { children: React.ReactNode }) => children,
}));
vi.mock('../../resources/js/components/TranslationStatus', () => ({ TranslationStatus: () => null }));
vi.mock('../../resources/js/hooks/useTranslator', () => ({
    useTranslator: () => ({ status: 'ready', session: translator, start: vi.fn(), progress: null }),
}));

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
    translator.translate.mockReset();
});

it('retries failed translations without translating successful entries again', async () => {
    translator.translate
        .mockResolvedValueOnce('こんにちは')
        .mockRejectedValueOnce(new Error('Translation failed'))
        .mockResolvedValueOnce('ありがとう');
    vi.stubGlobal(
        'fetch',
        vi
            .fn()
            .mockResolvedValueOnce({ ok: true, json: async () => ({ meaning: 'こんにちは' }) })
            .mockResolvedValueOnce({ ok: true, json: async () => ({ meaning: 'ありがとう' }) }),
    );

    render(
        <Vocabulary
            entries={[]}
            customEntries={[
                { id: 1, text: 'hello', meaning: null, source_url: null },
                { id: 2, text: 'thanks', meaning: null, source_url: null },
            ]}
        />,
    );

    expect(await screen.findByText('こんにちは')).toBeTruthy();
    fireEvent.click(await screen.findByRole('button', { name: '再試行' }));
    expect(await screen.findByText('ありがとう')).toBeTruthy();
    await waitFor(() => expect(translator.translate.mock.calls).toEqual([['hello'], ['thanks'], ['thanks']]));
});
