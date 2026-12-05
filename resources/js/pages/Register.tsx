import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Layout } from '../components/Layout';

export default function Register() {
    const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });
    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/register', { onFinish: () => form.reset('password', 'password_confirmation') });
    }
    return (
        <Layout>
            <Head title="新規登録" />
            <main className="auth-wrap">
                <h1>新規登録</h1>
                <form onSubmit={submit} className="auth-form">
                    <label htmlFor="name">お名前</label>
                    <input
                        id="name"
                        required
                        autoComplete="name"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    {form.errors.name && <p className="error">{form.errors.name}</p>}
                    <label htmlFor="email">メールアドレス</label>
                    <input
                        id="email"
                        type="email"
                        required
                        autoComplete="email"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                    />
                    {form.errors.email && <p className="error">{form.errors.email}</p>}
                    <label htmlFor="password">パスワード（8文字以上）</label>
                    <input
                        id="password"
                        type="password"
                        required
                        minLength={8}
                        autoComplete="new-password"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                    />
                    {form.errors.password && <p className="error">{form.errors.password}</p>}
                    <label htmlFor="password_confirmation">パスワード（確認）</label>
                    <input
                        id="password_confirmation"
                        type="password"
                        required
                        minLength={8}
                        autoComplete="new-password"
                        value={form.data.password_confirmation}
                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                    />
                    <button className="primary-button" disabled={form.processing}>
                        新規登録
                    </button>
                </form>
                <p className="auth-switch">
                    アカウントをお持ちの方は <Link href="/login">ログイン</Link>
                </p>
            </main>
        </Layout>
    );
}
