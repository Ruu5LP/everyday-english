import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

function loadExtension() {
    let install;
    let click;
    const menus = [];
    const tabs = [];
    const chrome = {
        runtime: {
            onInstalled: {
                addListener: (listener) => {
                    install = listener;
                },
            },
        },
        contextMenus: {
            create: (menu) => menus.push(menu),
            onClicked: {
                addListener: (listener) => {
                    click = listener;
                },
            },
        },
        tabs: {
            create: (tab) => {
                tabs.push(tab);
                return Promise.resolve(tab);
            },
        },
    };
    const script = readFileSync(new URL('../../chrome-extension/background.js', import.meta.url), 'utf8');
    vm.runInNewContext(script, { chrome, URL, URLSearchParams });
    return { install: () => install(), click: (info) => click(info), menus, tabs };
}

test('selection menu opens a capture with the selected text and its page', () => {
    const extension = loadExtension();
    extension.install();
    assert.equal(extension.menus[0].id, 'save-to-vocabulary');
    assert.equal(extension.menus[0].contexts[0], 'selection');
    extension.click({
        menuItemId: 'save-to-vocabulary',
        selectionText: '  nice & easy  ',
        pageUrl: 'https://example.com/article?word=a%26b',
    });
    const capture = new URL(extension.tabs[0].url);
    const data = new URLSearchParams(capture.hash.slice(1));
    assert.equal(capture.origin + capture.pathname, 'http://127.0.0.1:8000/capture');
    assert.equal(data.get('text'), 'nice & easy');
    assert.equal(data.get('source_url'), 'https://example.com/article?word=a%26b');
});

test('ignores empty selections and removes URL credentials', () => {
    const extension = loadExtension();
    extension.click({ menuItemId: 'save-to-vocabulary', selectionText: '   ' });
    assert.equal(extension.tabs.length, 0);
    extension.click({
        menuItemId: 'save-to-vocabulary',
        selectionText: 'hello',
        pageUrl: 'https://user:pass@example.com/page',
    });
    const data = new URLSearchParams(new URL(extension.tabs[0].url).hash.slice(1));
    assert.equal(data.get('source_url'), 'https://example.com/page');
});

test('removes sensitive query parameters and fragments while keeping ordinary parameters', () => {
    const extension = loadExtension();
    extension.click({
        menuItemId: 'save-to-vocabulary',
        selectionText: 'hello',
        pageUrl: 'https://example.com/article?id=42&access_token=private&API_KEY=private#secret',
    });
    const data = new URLSearchParams(new URL(extension.tabs[0].url).hash.slice(1));
    assert.equal(data.get('source_url'), 'https://example.com/article?id=42');
});

test('saves text without an unsafe or invalid source URL', () => {
    const extension = loadExtension();
    for (const pageUrl of ['javascript:alert(1)', 'not a url']) {
        extension.click({ menuItemId: 'save-to-vocabulary', selectionText: 'hello', pageUrl });
    }
    assert.equal(extension.tabs.length, 2);
    for (const tab of extension.tabs) {
        const data = new URLSearchParams(new URL(tab.url).hash.slice(1));
        assert.equal(data.get('text'), 'hello');
        assert.equal(data.has('source_url'), false);
    }
});
