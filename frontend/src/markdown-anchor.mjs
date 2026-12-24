// Resolve against the current preview so partial edits also update duplicate numbering.
export function findMarkdownHeading(container, anchor) {
    const fragment = anchor.normalize('NFC').toLowerCase().replace(/\s/g, '-');
    const used = new Set();
    const nextSuffix = new Map();

    for (const heading of container.querySelectorAll('h1, h2, h3, h4, h5, h6')) {
        const base = heading.textContent.trim().normalize('NFC').toLowerCase()
            .replace(/[^\p{L}\p{M}\p{N}\s_-]/gu, '')
            .replace(/\s/g, '-');
        let slug = base;
        let suffix = nextSuffix.get(base) ?? 1;
        while (used.has(slug)) {
            slug = `${base}-${suffix++}`;
        }
        if (slug === fragment) return heading;
        used.add(slug);
        nextSuffix.set(base, suffix);
    }
    return null;
}
