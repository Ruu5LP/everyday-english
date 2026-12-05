import { Head } from '@inertiajs/react';
import { Layout } from '../components/Layout';

export default function Terms() {
    return (
        <Layout>
            <Head title="利用規約" />
            <main className="wrap info-page">
                <h1>利用規約</h1>
                <section>
                    <h2>サービスについて</h2>
                    <p>
                        Everyday
                        English（以下「本サービス」）は、英語学習に役立つ記事や動画、音声の紹介と、単語・表現の保存機能を提供します。本規約は、本サービスの利用に適用されます。
                    </p>
                </section>
                <section>
                    <h2>アカウント</h2>
                    <p>
                        単語帳を利用するには、アカウントの登録が必要です。登録したメールアドレスとパスワードは、ご自身で適切に管理してください。
                    </p>
                </section>
                <section>
                    <h2>禁止事項</h2>
                    <p>本サービスの利用にあたり、次の行為は禁止します。</p>
                    <ul>
                        <li>法令に違反する行為や、他の人の権利を侵害する行為</li>
                        <li>他の利用者のアカウントを不正に使用する行為</li>
                        <li>本サービスの運営を妨げる行為や、不正アクセスを試みる行為</li>
                    </ul>
                </section>
                <section>
                    <h2>外部サイトについて</h2>
                    <p>
                        記事、動画、音声は、それぞれの提供元のサイトで公開されています。リンク先の内容や利用条件は、各サイトをご確認ください。
                    </p>
                </section>
                <section>
                    <h2>サービスの変更・停止</h2>
                    <p>本サービスの内容は、変更または停止される場合があります。</p>
                </section>
                <section>
                    <h2>利用規約の変更</h2>
                    <p>本規約を変更する場合は、変更内容を本サービス上でお知らせします。</p>
                </section>
            </main>
        </Layout>
    );
}
