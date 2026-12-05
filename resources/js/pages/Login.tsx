import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Layout } from '../components/Layout';

export default function Login() {
    const form = useForm({ email: '', password: '' });
    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    }
    return (
        <Layout>
            <Head title="ログイン" />
            <main className="auth-wrap">
                <h1>ログイン</h1>
                <form onSubmit={submit} className="auth-form">
                    <label htmlFor="email">メールアドレス</label>
                    <input
                        id="email"
                        type="email"
                        autoComplete="email"
                        required
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                    />
                    {form.errors.email && <p className="error">{form.errors.email}</p>}
                    <label htmlFor="password">パスワード</label>
                    <input
                        id="password"
                        type="password"
                        autoComplete="current-password"
                        required
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                    />
                    {form.errors.password && <p className="error">{form.errors.password}</p>}
                    <button className="primary-button" disabled={form.processing}>
                        ログイン
                    </button>
                </form>
                <p className="auth-switch">
                    アカウントをお持ちでない方は <Link href="/register">新規登録</Link>
                </p>
            </main>
        </Layout>
    );
}
