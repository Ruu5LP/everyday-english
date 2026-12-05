// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vite-plus/test';
import Capture from '../../resources/js/pages/Capture';

const translator = vi.hoisted(() => ({ translate: vi.fn<(text: string) => Promise<string>>() }));

vi.mock('@inertiajs/react', async () => {
    const { useCallback, useState } = await import('react');
    return {
        Head: () => null,
        usePage: () => ({ props: { user: { name: 'Test', email: 'test@example.com' } } }),
        useForm: (initial: { text: string; meaning: string; source_url: string }) => {
            const [data, setData] = useState(initial);
            const update = useCallback(
                (value: typeof initial | ((previous: typeof initial) => typeof initial) | string, field?: string) => {
                    if (typeof value === 'string') setData((current) => ({ ...current, [value]: field }));
                    else setData(value);
                },
                [],
            );
            return { data, setData: update, errors: {}, processing: false, post: vi.fn() };
        },
    };
});
vi.mock('../../resources/js/components/Layout', () => ({
    Layout: ({ children }: { children: React.ReactNode }) => children,
}));
vi.mock('../../resources/js/components/TranslationStatus', () => ({ TranslationStatus: () => null }));
vi.mock('../../resources/js/hooks/useTranslator', () => ({
    useTranslator: () => ({ status: 'ready', session: translator, start: vi.fn(), progress: null }),
}));

beforeEach(() => {
    sessionStorage.clear();
    history.replaceState(null, '', '/capture#text=hello&source_url=https%3A%2F%2Fexample.com');
    translator.translate.mockReset();
});
afterEach(() => cleanup());

it('loads the selected text and displays its translation', async () => {
    translator.translate.mockResolvedValue('こんにちは');
    render(<Capture />);

    expect(await screen.findByDisplayValue('hello')).toBeTruthy();
    expect(await screen.findByDisplayValue('こんにちは')).toBeTruthy();
    expect(screen.queryByText('翻訳中…')).toBeNull();
    expect(screen.getByDisplayValue('https://example.com')).toBeTruthy();
    expect(window.location.hash).toBe('');
});

it('does not replace a meaning entered while translation is in progress', async () => {
    let finishTranslation: (value: string) => void = () => {
        throw new Error('Translation was not started');
    };
    translator.translate.mockImplementation(
        () =>
            new Promise((resolve) => {
                finishTranslation = resolve;
            }),
    );
    render(<Capture />);

    await screen.findByDisplayValue('hello');
    await waitFor(() => expect(translator.translate).toHaveBeenCalledWith('hello'));
    fireEvent.change(screen.getByLabelText('意味・メモ（任意）'), { target: { value: '自分の意味' } });
    await act(async () => {
        finishTranslation('こんにちは');
    });
    expect((screen.getByLabelText('意味・メモ（任意）') as HTMLTextAreaElement).value).toBe('自分の意味');
});
