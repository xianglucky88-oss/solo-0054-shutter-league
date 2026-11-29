import {api} from './api.js';
import {byId, button, element} from './dom.js';
import {populateLenses} from './camera.js';
import {field} from './field.js';
import {contactSheet} from './contact-sheet.js';
import {exhibition} from './exhibition.js';
import {standings} from './standings.js';

let state;
let pending = false;

function render() {
    populateLenses(state.lenses);
    field(state, act, pending);
    contactSheet(state, act, pending);
    exhibition(state, pending);
    standings(state);
    byId('status').textContent = `Heat ${state.heatNumber} · Turn ${state.turn}/${state.turns} · ${state.frames} exposures · ${state.weather.name} · Light ${state.light}`;
    if (state.heat) localStorage.setItem('shutter-heat', state.heat);
}

function showPanel(...nodes) {
    const panel = byId('submission-panel');
    panel.replaceChildren(...nodes);
    panel.hidden = nodes.length === 0;
}

function heatLabel(heat) {
    return heat.replace('heat-', 'Heat ');
}

// handleSubmission renders the outcome of a submit request. Only a settled
// receipt (or an already-settled receipt) is shown as success; a confirm step
// only asks the host to review the current list first.
function handleSubmission(submission) {
    if (!submission) return;
    if (submission.status === 'settled') {
        const r = submission.receipt.result;
        showPanel(element('h2', `${heatLabel(submission.receipt.heat)} official`), element('p', `${r.award} · ${r.photoPoints} photograph points + ${r.bonus} assignment points = ${r.total}.`), element('p', 'See the league standings for the full breakdown.'));
    } else if (submission.status === 'already-settled') {
        const r = submission.receipt.result;
        showPanel(element('h2', `${heatLabel(submission.receipt.heat)} already submitted`), element('p', `${r.award} · ${r.total} total. The official exhibition is shown in the standings.`));
    } else if (submission.status === 'confirm') {
        const list = element('ol');
        for (const photo of submission.exhibits) {
            list.append(element('li', `${photo.appearance.subject.name} · ${photo.score.total}`));
        }
        const ids = submission.exhibits.map(photo => photo.id);
        const confirm = button('Confirm this list and submit', () => {
            showPanel();
            sendSubmit(ids);
        });
        showPanel(element('h2', 'Review the exhibition'), element('p', 'The exhibition on another page has changed. Check the current list, then confirm.'), list, confirm);
    }
}

async function send(action) {
    if (!state || pending) return null;
    pending = true;
    byId('error').textContent = '';
    render();
    try {
        const data = await api('/api/actions', action);
        state = data;
        return data;
    } catch (error) {
        if (error.payload) state = error.payload;
        byId('error').textContent = error.message;
        return error.payload || null;
    } finally {
        pending = false;
        render();
    }
}

async function act(action) {
    await send({...action, heat: state.heat});
}

async function sendSubmit(exhibits) {
    const data = await send({kind: 'submit', heat: state.heat, exhibits});
    if (data) handleSubmission(data.submission);
}

byId('wait').onclick = () => act({kind: 'wait'});
byId('reset').onclick = () => act({kind: 'reset'});
byId('submit').onclick = () => {
    if (!state || pending) return;
    // Submit exactly the list shown on this page; the server compares it with
    // the open heat and asks us to review first if they differ.
    sendSubmit([...state.exhibits]);
};

// recover asks the server whether the heat this browser last worked on settled,
// so a lost response or restart is resolved rather than guessed at.
async function recover(saved) {
    if (!saved || !state || saved === state.heat) return;
    try {
        const status = await api(`/api/heats/${encodeURIComponent(saved)}`);
        if (status.state === 'settled' && status.receipt) {
            showPanel(element('h2', `${heatLabel(saved)} settled while you were away`), element('p', `Recovered receipt: ${status.receipt.result.award} · ${status.receipt.result.total} total.`));
        }
    } catch (error) {
        // No record of that heat means it was abandoned; nothing to recover.
    }
}

// The heat this browser was last working on, read before render replaces it.
const lastHeat = localStorage.getItem('shutter-heat');
try {
    state = await api('/api/game');
    render();
    await recover(lastHeat);
} catch (error) {
    byId('error').textContent = error.message;
}
