// Only explicit document jumps animate. Typing, manual scrolling and tab restoration
// keep their normal timing.
const motions = new Map();
const interrupts = ['wheel', 'touchstart', 'pointerdown', 'keydown'];

export function stopDocumentScroll() {
    for (const cancel of motions.values()) cancel();
}

export function isScrolling(scroller) {
    return motions.has(scroller);
}

export function smoothScrollTo(scroller, destination, onFinish) {
    if (!scroller) return;
    motions.get(scroller)?.();
    const win = scroller.ownerDocument?.defaultView;
    const start = scroller.scrollTop;
    const readTarget = () => {
        const top = typeof destination === 'function' ? destination() : destination;
        return Math.max(0, Math.min(top, scroller.scrollHeight - scroller.clientHeight));
    };
    const target = readTarget();
    const distance = Math.abs(target - start);
    if (distance < 1 || !win?.requestAnimationFrame || win.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
        scroller.scrollTop = target;
        onFinish?.();
        return;
    }

    const duration = Math.min(580, 240 + 5 * Math.sqrt(distance));
    let firstFrame;
    let frame;
    function cancel() {
        win.cancelAnimationFrame(frame);
        motions.delete(scroller);
        for (const event of interrupts) win.removeEventListener(event, cancel, true);
    }
    function step(time) {
        firstFrame ??= time;
        const t = Math.min(1, (time - firstFrame) / duration);
        // Quintic smootherstep has zero velocity and acceleration at both ends.
        const progress = t * t * t * (10 + t * (6 * t - 15));
        scroller.scrollTop = start + (readTarget() - start) * progress;
        if (t < 1) {
            frame = win.requestAnimationFrame(step);
        } else {
            cancel();
            onFinish?.();
        }
    }
    motions.set(scroller, cancel);
    for (const event of interrupts) win.addEventListener(event, cancel, { capture: true, passive: true });
    frame = win.requestAnimationFrame(step);
}

export function scrollToElement(scroller, target, align = 'start') {
    if (!scroller || !target) return;
    const frame = target.ownerDocument?.defaultView?.frameElement;
    const offset = frame && target.ownerDocument !== scroller.ownerDocument
        ? frame.getBoundingClientRect().top + frame.clientTop : 0;
    const rect = target.getBoundingClientRect();
    const top = scroller.scrollTop + offset + rect.top - scroller.getBoundingClientRect().top - scroller.clientTop;
    smoothScrollTo(scroller, align === 'center' ? top + (rect.height - scroller.clientHeight) / 2 : top);
}

export function scrollToEditorPosition(view, pos, align = 'center', onFinish) {
    const scroller = view.scrollDOM;
    const doc = view.state.doc;
    // Offscreen CodeMirror blocks are estimates until they enter the viewport.
    smoothScrollTo(scroller, () => {
        if (view.state.doc !== doc) return scroller.scrollTop;
        const block = view.lineBlockAt(pos);
        const top = block.top + view.documentPadding.top;
        if (align === 'start') return pos === 0 ? 0 : top - 20;
        const rect = view.coordsAtPos(pos);
        if (rect) {
            return scroller.scrollTop + (rect.top + rect.bottom) / 2
                - scroller.getBoundingClientRect().top - scroller.clientHeight / 2;
        }
        return top + (block.height - scroller.clientHeight) / 2;
    }, () => {
        if (view.state.doc === doc) onFinish?.();
    });
}
