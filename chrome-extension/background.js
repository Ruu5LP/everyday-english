const MENU_ID = 'save-to-vocabulary';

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
    if (info.frameUrl || info.pageUrl) {
        const source = new URL(info.frameUrl || info.pageUrl);
        source.username = '';
        source.password = '';
        params.set('source_url', source.href);
    }
    chrome.tabs.create({ url: `http://127.0.0.1:8000/capture#${params}` });
});
