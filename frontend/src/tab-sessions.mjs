// The active editor lives in global state; inactive editors live on their tabs.
export function collectUnsavedSessions(state) {
    return state.tabs.flatMap(tab => {
        const active = tab.id === state.activeTabId;
        const editor = active ? state : tab;
        const content = editor.currentMarkdownSource || '';
        if (!editor.isEditing || content === (editor.editorOriginalContent || '')) return [];
        return [{
            TabID: tab.id,
            IsEditing: true,
            HasUnsaved: true,
            CurrentPath: editor.editingSourcePath || (active ? state.currentFilePath : tab.path) || '',
            OriginalContent: editor.editorOriginalContent ?? "",
            Content: content,
            Title: tab.title || '',
        }];
    });
}

// A tab can outlive several sessions, including a second edit of the same path.
export function trackEditSession(state, tab) {
    const session = tab.editSession;
    const owner = () => state.activeTabId === tab.id ? state : tab;
    const source = () => owner().editingSourcePath || (owner() === state ? state.currentFilePath : tab.path);
    const path = source();
    return () => state.tabs.includes(tab) && tab.editSession === session &&
        owner().isEditing && source() === path;
}
