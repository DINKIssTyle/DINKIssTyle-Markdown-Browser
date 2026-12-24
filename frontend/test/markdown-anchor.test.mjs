import test from 'node:test';
import assert from 'node:assert/strict';
import { smoothScrollTo, scrollToElement } from '../src/smooth-scroll.mjs';
import { findMarkdownHeading } from '../src/markdown-anchor.mjs';

import { controller } from '../test-support/controller.mjs';

function preview(...titles) {
    const headings = titles.map(textContent => ({ textContent }));
    return { headings, querySelectorAll: () => headings };
}

test('matches Korean table of contents fragments with numbering and punctuation', () => {
    const doc = preview('1. 소개', '4. 채팅창(PWA) 사용 가이드', '팀장 에이전트의 멘션과 작업 위임');
    assert.equal(findMarkdownHeading(doc, '1-소개'), doc.headings[0]);
    assert.equal(findMarkdownHeading(doc, '4-채팅창pwa-사용-가이드'), doc.headings[1]);
    assert.equal(findMarkdownHeading(doc, '팀장-에이전트의-멘션과-작업-위임'.normalize('NFD')), doc.headings[2]);
    assert.equal(findMarkdownHeading(doc, '없는-제목'), null);
});

test('resolves duplicate headings in document order after edits', () => {
    const doc = preview('설정', '설정-1', '설정', '설정');
    assert.equal(findMarkdownHeading(doc, '설정-2'), doc.headings[2]);
    doc.headings[1].textContent = '소개';
    assert.equal(findMarkdownHeading(doc, '설정-2'), doc.headings[3]);
});

test('anchor history restores scroll positions, supports forward and branches only on valid links', () => {
    const path = '/guide.md';
    const state = { currentFilePath: path, navIndex: 1, navHistory: [
        { path: '/previous.md', scroll: 20 }, { path, scroll: 0 },
    ] };
    const scroller = {
        scrollTop: 125, scrollHeight: 2500, clientHeight: 500, clientTop: 0,
        getBoundingClientRect: () => ({ top: 0 }),
    };
    const tab = {};
    const button = () => ({ querySelector: () => null });
    const el = {
        btnBack: button(), btnForward: button(), btnHome: button(),
        markdownContainer: {
            querySelector: () => null,
            querySelectorAll: () => ['소개', '설정', '기타'].map((textContent, i) => ({
                textContent, getBoundingClientRect: () => ({ top: (i + 1) * 500 - scroller.scrollTop }),
            })),
        },
    };
    const render = controller('main-render.js', {
        state, el, getScroller: () => scroller, scrollToElement, findMarkdownHeading, CSS: { escape: value => value }, LogInfo() {},
        document: { documentElement: { classList: { contains: () => false } } },
        DEFAULT_CONTENT_FONT_SIZE: 16, mermaid: { initialize() {} }, getCurrentAccentColor: () => '#000000',
    }, ['scrollToAnchor', 'hideLinkTooltip']);
    const nav = controller('main-navigation.js', {
        state, el, smoothScrollTo, ...render, getScroller: () => scroller, getActiveTab: () => tab,
        isActiveMarkdownEditTab: () => false,
        splitLinkTarget: href => ({ pathPart: '', anchor: href.slice(1) }),
        saveCurrentScroll() { state.navHistory[state.navIndex].scroll = scroller.scrollTop; },
        syncTabFromGlobals(t) { t.navIndex = state.navIndex; },
    }, ['resolveLink', 'goBack', 'goForward']);

    nav.resolveLink('#소개');
    scroller.scrollTop = 560;
    nav.resolveLink('#설정');
    assert.equal(scroller.scrollTop, 1000);
    nav.goBack();
    assert.equal(scroller.scrollTop, 560);
    nav.goBack();
    assert.equal(scroller.scrollTop, 125);
    assert.equal(tab.navIndex, 1);
    assert.equal(el.btnForward.disabled, false);
    nav.goForward();
    assert.equal(scroller.scrollTop, 560);
    nav.resolveLink('#없음');
    assert.equal(state.navIndex, 2);
    nav.goForward();
    assert.equal(scroller.scrollTop, 1000);
    nav.goBack();
    nav.resolveLink('#기타');
    assert.equal(el.btnForward.disabled, true);
    assert.equal(state.navHistory.length, 4);
    assert.equal(state.navHistory[3].anchor, '기타');
});
