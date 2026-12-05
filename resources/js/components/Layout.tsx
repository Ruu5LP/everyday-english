import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export type User = { name: string; email: string };
export type Phrase = { key: string; english: string; meaning: string; note: string; category: string };
const currentYear = new Date().getFullYear();

export function Layout({ children }: { children: ReactNode }) {
    const { user } = usePage<{ user: User | null }>().props;

    return (
        <div className="site">
            <header className="header">
                <div className="header-inner wrap">
                    <Link href="/" className="brand">
                        Everyday English
                    </Link>
                    <nav className="nav" aria-label="メインメニュー">
                        <Link href="/">記事</Link>
                        <Link href="/vocabulary">単語帳</Link>
                        {user ? (
                            <Link href="/logout" method="post" as="button" className="nav-login">
                                ログアウト
                            </Link>
                        ) : (
                            <Link href="/login" className="nav-login">
                                ログイン
                            </Link>
                        )}
                    </nav>
                </div>
            </header>
            {children}
            <footer className="footer">
                <div className="wrap">
                    <div className="footer-inner">
                        <Link href="/" className="footer-brand">
                            Everyday English
                        </Link>
                        <nav className="footer-nav" aria-label="フッターメニュー">
                            <Link href="/">記事</Link>
                            <Link href="/vocabulary">単語帳</Link>
                            <Link href="/terms">利用規約</Link>
                            {user ? (
                                <Link href="/logout" method="post" as="button">
                                    ログアウト
                                </Link>
                            ) : (
                                <>
                                    <Link href="/login">ログイン</Link>
                                    <Link href="/register">新規登録</Link>
                                </>
                            )}
                        </nav>
                    </div>
                    <div className="footer-bottom">© {currentYear} Everyday English</div>
                </div>
            </footer>
        </div>
    );
}
