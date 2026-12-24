import test from 'node:test';
import assert from 'node:assert/strict';
import { smoothScrollTo, scrollToElement, scrollToEditorPosition, stopDocumentScroll, isScrolling } from '../src/smooth-scroll.mjs';

function fixture(reduced = false) {
    const frames = new Map(), listeners = new Map();
    let id = 0;
    const win = {
        matchMedia: () => ({ matches: reduced }),
        requestAnimationFrame(fn) { frames.set(++id, fn); return id; },
        cancelAnimationFrame(key) { frames.delete(key); },
        addEventListener(name, fn) { listeners.set(name, fn); },
        removeEventListener(name) { listeners.delete(name); },
    };
    const scroller = {
        ownerDocument: { defaultView: win },
        scrollTop: 0, clientTop: 0, clientHeight: 400, scrollHeight: 3000,
        getBoundingClientRect: () => ({ top: 50 }),
    };
    function tick(time) {
        for (const [id, fn] of [...frames]) { frames.delete(id); fn(time); }
        return scroller.scrollTop;
    }
    return { scroller, tick, listeners };
}

test('S curve accelerates into the midpoint and decelerates symmetrically', () => {
    const { scroller, tick, listeners } = fixture();
    smoothScrollTo(scroller, 1600);
    const points = [0, 110, 220, 330, 440].map(tick);
    assert.equal(points[0], 0);
    assert.ok(points[1] > 0 && points[1] < 400);
    assert.equal(points[2], 800);
    assert.equal(points[3], 1600 - points[1]);
    assert.equal(points[4], 1600);
    assert.equal(listeners.size, 0);
});

test('new destinations replace old ones and wheel input or tab change stops movement', () => {
    const { scroller, tick, listeners } = fixture();
    smoothScrollTo(scroller, 1600, assert.fail);
    tick(0);
    assert.equal(tick(220), 800);
    smoothScrollTo(scroller, 0);
    assert.equal(tick(230), 800);
    const interrupted = tick(320);
    assert.ok(interrupted < 800);
    listeners.get('wheel')();
    assert.equal(tick(800), interrupted);
    assert.equal(isScrolling(scroller), false);
    smoothScrollTo(scroller, 2000);
    stopDocumentScroll();
    assert.equal(tick(1500), interrupted);
});

test('reduced motion is immediate and element jumps use viewport alignment and bounds', () => {
    const { scroller } = fixture(true);
    const target = { getBoundingClientRect: () => ({ top: 850 - scroller.scrollTop, height: 20 }) };
    scrollToElement(scroller, target);
    assert.equal(scroller.scrollTop, 800);
    scrollToElement(scroller, target, 'center');
    assert.equal(scroller.scrollTop, 610);
    smoothScrollTo(scroller, 9999);
    assert.equal(scroller.scrollTop, 2600);
    smoothScrollTo(scroller, -40);
    assert.equal(scroller.scrollTop, 0);
    assert.equal(isScrolling(scroller), false);
});

test('editor navigation accounts for line measurements changing during a jump', () => {
    const { scroller, tick } = fixture();
    let top = 1610;
    const view = { scrollDOM: scroller, state: { doc: {} }, documentPadding: { top: 10 }, lineBlockAt: () => ({ top }) };
    scrollToEditorPosition(view, 42, 'start');
    tick(0);
    assert.equal(tick(220), 800);
    top = 1580;
    assert.equal(tick(440), 1570);
});
