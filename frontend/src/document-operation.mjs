// Capture offsets together with the document they refer to, before starting I/O.
export function captureEdit(state, view) {
    const tab = state.tabs.find(item => item.id === state.activeTabId);
    const { from, to, head, anchor, empty } = view.state.selection.main;
    const docText = view.state.doc.toString();
    return {
        tabId: tab.id, session: tab.editSession,
        path: state.editingSourcePath || state.currentFilePath,
        docText, selection: { from, to, head, anchor, empty, isAllSelected: from === 0 && to === docText.length },
    };
}

export function applyCapturedEdit(state, view, request, text, mode, onBackgroundChange) {
    const tab = state.tabs.find(item => item.id === request.tabId);
    if (!tab || tab.editSession !== request.session) return false;
    const active = tab.id === state.activeTabId;
    const editor = active ? state : tab;
    const path = editor.editingSourcePath || (active ? state.currentFilePath : tab.path);
    const snapshot = active ? view?.state : tab.editorState;
    if (!editor.isEditing || path !== request.path || !snapshot ||
        editor.currentMarkdownSource !== request.docText || snapshot.doc.toString() !== request.docText) return false;

    const { from, to, head } = request.selection;
    const start = mode === 'insert' ? head : from;
    const end = mode === 'insert' ? head : to;
    const cursor = start + text.length;
    const spec = {
        changes: { from: start, to: end, insert: text },
        selection: { anchor: mode === 'replace' ? start : cursor, head: cursor },
    };
    if (active) {
        view.dispatch(spec);
    } else {
        const next = snapshot.update(spec).state;
        tab.editorState = next;
        tab.currentMarkdownSource = next.doc.toString();
        tab.editorSelection = { anchor: next.selection.main.anchor, head: next.selection.main.head };
        tab.editorSelections ??= {};
        tab.editorSelections[path] = tab.editorSelection;
        onBackgroundChange(tab);
    }
    return true;
}
