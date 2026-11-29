import {api} from './api.js';
import {byId} from './dom.js';
import {populateLenses} from './camera.js';
import {field} from './field.js';
import {contactSheet} from './contact-sheet.js';
import {exhibition} from './exhibition.js';

let state;
let pending = false;
function render() {
    populateLenses(state.lenses);
    field(state, act, pending);
    contactSheet(state, act, pending);
    exhibition(state, pending);
}
async function act(action) {
    if (!state || pending) return;
    pending = true;
    byId('error').textContent = '';
    render();
    try { state = await api('/api/actions', action); }
    catch (error) { byId('error').textContent = error.message; }
    finally { pending = false; render(); }
}
byId('wait').onclick = () => act({kind:'wait'});
byId('reset').onclick = () => act({kind:'reset'});
byId('submit').onclick = () => act({kind:'submit'});
byId('camera').elements.lens.addEventListener('change', () => { if (state) render(); });
try { state = await api('/api/game'); render(); }
catch (error) { byId('error').textContent = error.message; }
