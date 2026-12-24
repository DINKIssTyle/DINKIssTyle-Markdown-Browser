export function matchesPath(path, root, directory = false) {
    if (!path || !root) return false;
    if (path === root) return true;
    if (!directory) return false;
    const prefix = root.replace(/[\\/]+$/, '');
    return path.startsWith(prefix + '/') || path.startsWith(prefix + '\\');
}

export function renamedPath(path, oldPath, newPath, directory) {
    return matchesPath(path, oldPath, directory) ? newPath + path.slice(oldPath.length) : path;
}

export function dirtyDocumentsUnder(state, path, directory) {
    const drafts = new Map();
    for (const tab of state.tabs) {
        const editor = state.activeTabId === tab.id ? state : tab;
        const source = editor.editingSourcePath || tab.path;
        if (editor.isEditing && matchesPath(source, path, directory) &&
            editor.currentMarkdownSource !== editor.editorOriginalContent) {
            drafts.set(tab.id, editor.currentMarkdownSource);
        }
    }
    return drafts;
}
