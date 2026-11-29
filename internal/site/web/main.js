import {api} from './api.js';
import {byId} from './dom.js';
import {populateLenses} from './camera.js';
import {field} from './field.js';
import {contactSheet, clearPairPicks} from './contact-sheet.js';
import {exhibition} from './exhibition.js';

let state;
let pending = false;
function render() {
    populateLenses(state.lenses);
    field(state, act, pending);
    contactSheet(state, act, pending);
    exhibition(state, act, pending);
}
async function act(action) {
    if (!state || pending) return;
    pending = true;
    byId('error').textContent = '';
    render();
    try {
        state = await api('/api/actions', action);
        if (action.kind === 'reset' || action.kind === 'diptych' || action.kind === 'unexhibit' || action.kind === 'accept') clearPairPicks();
    } catch (error) {
        byId('error').textContent = error.message;
        try { state = await api('/api/game'); } catch { /* keep the last good view */ }
    }
    finally { pending = false; render(); }
}
byId('wait').onclick = () => act({kind:'wait'});
byId('reset').onclick = () => act({kind:'reset'});
byId('submit').onclick = () => act({kind:'submit'});
byId('suggest').onclick = () => act({kind:'preview'});
try { state = await api('/api/game'); render(); }
catch (error) { byId('error').textContent = error.message; }
