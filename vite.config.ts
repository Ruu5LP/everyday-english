import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', '**/storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
        plugins: ['react', 'typescript', 'unicorn', 'oxc'],
        rules: {
            'react/rules-of-hooks': 'error',
            'react/exhaustive-deps': 'error',
            'typescript/no-floating-promises': 'error',
            'typescript/no-misused-promises': 'error',
            'typescript/no-explicit-any': 'error',
        },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', '**/storage/**'],
    },
    plugins:
        lazyPlugins(() => [
            laravel({
                input: ['resources/css/app.css', 'resources/js/app.tsx'],
                refresh: false,
                detectTls: false,
            }),
            inertia(),
            react(),
            tailwindcss(),
        ]) ?? [],
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
