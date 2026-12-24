import test from 'node:test';
import assert from 'node:assert/strict';
import { EditorState } from '@codemirror/state';
import { history, undoDepth } from '@codemirror/commands';
import { captureEdit, applyCapturedEdit } from '../src/document-operation.mjs';
import { dirtyDocumentsUnder, matchesPath, renamedPath } from '../src/document-paths.mjs';
import { controller } from '../test-support/controller.mjs';

function editors() {
    const doc = 'abc DEF';
    const editorState = EditorState.create({ doc, selection: { anchor: 4, head: 7 }, extensions: [history()] });
    const a = { id: 'a', path: '/a.md', currentMarkdownSource: doc, editorOriginalContent: 'old', isEditing: true, editorState };
    const state = { ...a, currentFilePath: a.path, tabs: [a, { id: 'b', path: '/b.md' }], activeTabId: 'a' };
    const view = { state: editorState, dispatch(spec) { this.state = this.state.update(spec).state; } };
    const request = captureEdit(state, view);
    return { state, a, view, request };
}

test('background translation preserves the active selection and synchronizes the edited document', () => {
    const { state, a, view, request } = editors();
    state.activeTabId = 'b';
    const calls = [];
    assert.ok(applyCapturedEdit(state, view, request, 'link', 'links', tab => calls.push(tab.currentMarkdownSource)));
    assert.deepEqual(calls, ['abc link']);
    assert.equal(view.state.doc.toString(), 'abc DEF');
    assert.equal(undoDepth(a.editorState), 1);
    assert.equal(a.editorSelection.head, 8);
});

test('late AI results cannot overwrite a changed, closed or reopened editor', () => {
    for (const change of [h => h.state.currentMarkdownSource = 'NEW abc DEF', h => h.state.tabs.shift(),
        h => h.a.editSession = 2, h => h.state.isEditing = false, h => h.state.currentFilePath = '/other.md']) {
        const h = editors();
        change(h);
        assert.equal(applyCapturedEdit(h.state, h.view, h.request, 'XYZ', 'replace', assert.fail), false);
        assert.equal(h.view.state.doc.toString(), 'abc DEF');
    }
});

test('deleting a preview or changing a draft after confirmation keeps the original editor', async () => {
    const { state, a } = editors();
    a.editingPreviewPath = '/linked.md';
    state.activeTabId = 'b';
    const api = controller('main-tabs.js', {
        state, matchesPath, dirtyDocumentsUnder, getPathDirname: () => '/', showToast() {},
    }, ['discardTabsForDeletedPath']);
    await api.discardTabsForDeletedPath('/linked.md');
    assert.equal(a.editingPreviewPath, a.path);
    const confirmed = dirtyDocumentsUnder(state, a.path, false);
    a.currentMarkdownSource = 'another edit';
    await api.discardTabsForDeletedPath(a.path, { confirmed });
    assert.ok(state.tabs.includes(a));
});

test('folder rename respects path boundaries and nested documents', () => {
    assert.equal(renamedPath('/d/sub/a.md', '/d', '/new', true), '/new/sub/a.md');
    assert.equal(renamedPath('/docs/a.md', '/d', '/new', true), '/docs/a.md');
    assert.equal(renamedPath('D:\\d\\a.md', 'D:\\d', 'D:\\e', true), 'D:\\e\\a.md');
});

test('active AI replacement edits only the captured range and keeps it selected', () => {
    const { state, view, request } = editors();
    assert.ok(applyCapturedEdit(state, view, request, 'XYZ', 'replace', assert.fail));
    assert.equal(view.state.doc.toString(), 'abc XYZ');
    assert.equal(view.state.sliceDoc(view.state.selection.main.from, view.state.selection.main.to), 'XYZ');
});

test('a session follows a tab in the background but not a subsequent edit of the same file', async () => {
    const { trackEditSession } = await import('../src/tab-sessions.mjs');
    const { state, a } = editors();
    const current = trackEditSession(state, a);
    state.activeTabId = 'b';
    assert.ok(current());
    a.editSession = 2;
    assert.equal(current(), false);
});
