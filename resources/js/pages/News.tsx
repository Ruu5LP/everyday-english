import { Head, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Layout } from '../components/Layout';

type Article = { title: string; source: string; url: string; category: string; image_url: string };
type Media = { title: string; source: string; kind: string; url: string; image: string };
type Props = { articles: Article[]; videos: Media[]; audio: Media[] };
const categories = ['すべて', '日常会話', '旅行英語', '単語・表現', '勉強法・教材'];
const fallbackVideos: Media[] = [
    {
        title: 'レストラン・カフェ英会話：英語で注文＆質問',
        source: 'YouTube',
        kind: '動画',
        url: 'https://www.youtube.com/watch?v=twMqs9Mn0q0',
        image: 'https://i.ytimg.com/vi/twMqs9Mn0q0/hqdefault.jpg',
    },
    {
        title: '日常の会話を聞いてみよう：What Is It?',
        source: 'VOA Learning English',
        kind: '動画・音声',
        url: 'https://learningenglish.voanews.com/a/lets-learn-english-lesson-4/3168920.html',
        image: 'https://gdb.voanews.com/c829a13b-9764-4b89-ad70-1edbdc3d8013_tv_w250_r1.jpg',
    },
];
export default function News({ articles, videos, audio }: Props) {
    const [category, setCategory] = useState('すべて');
    useEffect(() => {
        const refresh = () => {
            if (document.visibilityState === 'visible') router.reload({ only: ['articles', 'videos', 'audio'] });
        };
        const initial = window.setTimeout(refresh, 45_000);
        const interval = window.setInterval(refresh, 5 * 60_000);
        return () => {
            window.clearTimeout(initial);
            window.clearInterval(interval);
        };
    }, []);
    const media = [...(videos?.length ? videos : fallbackVideos), ...(audio ?? [])];
    const featured = articles[0];
    const matching = category === 'すべて' ? articles : articles.filter((article) => article.category === category);
    const visible = matching.filter(
        (article, index) =>
            (category !== 'すべて' || article.url !== featured?.url) &&
            matching.findIndex((item) => item.url === article.url) === index,
    );

    return (
        <Layout>
            <Head title="英語学習の記事" />
            <main className="wrap news-page">
                <div className="page-heading">
                    <h1>英語学習の記事</h1>
                    <p>日常会話や旅行に役立つ勉強法・教材を探せます。</p>
                </div>
                {featured && (
                    <section className="featured-section" aria-labelledby="featured-heading">
                        <h2 id="featured-heading" className="section-title">
                            注目の記事
                        </h2>
                        <a className="featured-article" href={featured.url} target="_blank" rel="noreferrer">
                            <div className="featured-image" aria-hidden="true">
                                {featured.image_url && (
                                    <img
                                        src={featured.image_url}
                                        alt=""
                                        referrerPolicy="no-referrer"
                                        onError={(event) => {
                                            event.currentTarget.hidden = true;
                                        }}
                                    />
                                )}
                            </div>
                            <div className="featured-content">
                                <div className="article-meta">
                                    <span>{featured.category}</span>
                                    <span>{featured.source}</span>
                                </div>
                                <h3>
                                    {featured.title}
                                    <span aria-hidden="true"> ↗</span>
                                    <span className="sr-only">（新しいタブで開きます）</span>
                                </h3>
                            </div>
                        </a>
                    </section>
                )}
                <section className="topics-section" aria-labelledby="topics-heading">
                    <h2 id="topics-heading" className="section-title">
                        テーマ別に読む
                    </h2>
                    <div className="topics-grid">
                        {['旅行英語', '日常会話'].map((topic) => (
                            <section className="topic" key={topic}>
                                <h3>{topic}</h3>
                                <div className="topic-list">
                                    {articles
                                        .filter(
                                            (article) => article.category === topic && article.url !== featured?.url,
                                        )
                                        .slice(0, 2)
                                        .map((article) => (
                                            <a
                                                className="topic-article"
                                                key={article.url}
                                                href={article.url}
                                                target="_blank"
                                                rel="noreferrer"
                                            >
                                                <div className="topic-image" aria-hidden="true">
                                                    <img
                                                        src={article.image_url}
                                                        alt=""
                                                        loading="lazy"
                                                        referrerPolicy="no-referrer"
                                                        onError={(event) => {
                                                            event.currentTarget.hidden = true;
                                                        }}
                                                    />
                                                </div>
                                                <div>
                                                    <span className="item-source">{article.source}</span>
                                                    <h4>
                                                        {article.title}
                                                        <span className="sr-only">（新しいタブで開きます）</span>
                                                    </h4>
                                                </div>
                                            </a>
                                        ))}
                                </div>
                            </section>
                        ))}
                    </div>
                </section>
                <section className="media-section" aria-labelledby="media-heading">
                    <h2 id="media-heading" className="section-title">
                        動画・音声
                    </h2>
                    <div className="media-grid">
                        {media.map((item) => (
                            <a className="media-card" href={item.url} target="_blank" rel="noreferrer" key={item.url}>
                                <div className="media-image" aria-hidden="true">
                                    {item.image && (
                                        <img
                                            src={item.image}
                                            alt=""
                                            loading="lazy"
                                            referrerPolicy="no-referrer"
                                            onError={(event) => {
                                                event.currentTarget.hidden = true;
                                            }}
                                        />
                                    )}
                                </div>
                                <div className="media-content">
                                    <div className="article-meta">
                                        <span>{item.kind}</span>
                                        <span>{item.source}</span>
                                    </div>
                                    <h3>
                                        {item.title}
                                        <span className="sr-only">（新しいタブで開きます）</span>
                                    </h3>
                                </div>
                            </a>
                        ))}
                    </div>
                </section>
                <h2 className="section-title articles-heading">記事一覧</h2>
                <div className="categories" aria-label="記事のカテゴリ">
                    {categories.map((item) => (
                        <button
                            type="button"
                            key={item}
                            className={category === item ? 'selected' : ''}
                            aria-pressed={category === item}
                            onClick={() => setCategory(item)}
                        >
                            {item}
                        </button>
                    ))}
                </div>
                <section className="article-list" aria-label="記事一覧">
                    {visible.map((article) => (
                        <article className="article" key={`${article.url}-${article.category}`}>
                            <div className="article-thumbnail" aria-hidden="true">
                                {article.image_url && (
                                    <img
                                        src={article.image_url}
                                        alt=""
                                        loading="lazy"
                                        referrerPolicy="no-referrer"
                                        onError={(event) => {
                                            event.currentTarget.hidden = true;
                                        }}
                                    />
                                )}
                            </div>
                            <div className="article-content">
                                <div className="article-meta">
                                    <span>{article.category}</span>
                                    <span>{article.source}</span>
                                </div>
                                <h2 className="article-title">
                                    <a href={article.url} target="_blank" rel="noreferrer">
                                        {article.title}
                                        <span aria-hidden="true"> ↗</span>
                                        <span className="sr-only">（新しいタブで開きます）</span>
                                    </a>
                                </h2>
                            </div>
                        </article>
                    ))}
                </section>
            </main>
        </Layout>
    );
}
