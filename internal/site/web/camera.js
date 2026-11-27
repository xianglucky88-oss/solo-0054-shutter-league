import {byId, element} from './dom.js';

export function populateLenses(lenses) {
    const select = byId('camera').elements.lens;
    if (select.length) return;
    for (const lens of lenses) {
        const option = element('option', `${lens.name} · distance ${lens.distance}`);
        option.value = lens.id;
        select.append(option);
    }
}
export function readCamera() {
    const form = new FormData(byId('camera'));
    return {lens: form.get('lens'), shutter: Number(form.get('shutter')), gain: Number(form.get('gain'))};
}
