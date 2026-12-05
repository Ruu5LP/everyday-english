const MENU_ID = 'save-to-vocabulary';
const SENSITIVE_PARAMETERS = new Set([
    'access_token',
    'id_token',
    'refresh_token',
    'token',
    'authorization',
    'auth',
    'api_key',
    'apikey',
    'password',
    'passwd',
    'secret',
    'session',
    'session_id',
    'code',
]);

chrome.runtime.onInstalled.addListener(() => {
    chrome.contextMenus.create({
        id: MENU_ID,
        title: '単語帳に保存',
        contexts: ['selection'],
        documentUrlPatterns: ['http://*/*', 'https://*/*'],
    });
});

chrome.contextMenus.onClicked.addListener((info) => {
    if (info.menuItemId !== MENU_ID || !info.selectionText?.trim()) return;

    const params = new URLSearchParams({ text: info.selectionText.trim() });
    const sourceUrl = info.frameUrl || info.pageUrl;
    if (sourceUrl) {
        try {
            const source = new URL(sourceUrl);
            if (source.protocol === 'http:' || source.protocol === 'https:') {
                source.username = '';
                source.password = '';
                source.hash = '';
                // Snapshot the keys before deleting so adjacent parameters are not skipped.
                for (const key of Array.from(source.searchParams.keys())) {
                    if (SENSITIVE_PARAMETERS.has(key.toLowerCase())) source.searchParams.delete(key);
                }
                params.set('source_url', source.href);
            }
        } catch {
            // Saving the selected text still works when the source URL is invalid.
        }
    }
    chrome.tabs.create({ url: `http://127.0.0.1:8000/capture#${params}` }).catch(() => {
        console.error('単語帳を開けませんでした。');
    });
});
