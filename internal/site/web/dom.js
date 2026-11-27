export const byId = id => document.getElementById(id);
export function element(tag, text) {
    const node = document.createElement(tag);
    if (text !== undefined) node.textContent = text;
    return node;
}
export function button(label, action, disabled = false) {
    const node = element('button', label);
    node.disabled = disabled;
    node.addEventListener('click', action);
    return node;
}
