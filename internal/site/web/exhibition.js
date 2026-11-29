import {byId, button, element} from './dom.js';
import {illustration} from './illustration.js';

function previewWork(work, photos) {
    const item = element('article');
    item.className = `work ${work.kind}`;
    item.append(element('h3', work.kind === 'diptych' ? `Contrast pair · ${work.score}` : `Single · ${work.score}`));
    for (const id of work.photos) {
        const photo = photos.find(candidate => candidate.id === id);
        if (photo) item.append(illustration(photo.appearance), element('p', `${photo.appearance.subject.name} · ${photo.appearance.pose} · #${id} · ${photo.score.total}`));
    }
    return item;
}

export function exhibition(game, act, locked) {
    const closed = locked || Boolean(game.result);
    byId('assignments').replaceChildren(...game.assignments.map(a => element('li', `${a.name} (+${a.bonus}) — ${a.earned ? 'Earned. ' : ''}${a.description}`)));
    byId('submit').disabled = closed || !game.works.length;
    byId('suggest').disabled = closed || game.works.length >= game.slots;

    const preview = game.preview;
    byId('preview').replaceChildren();
    if (preview && !game.result) {
        const heading = element('h3', 'Suggested additions');
        byId('preview').append(heading);
        if (!preview.works.length) byId('preview').append(element('p', 'No further works can fill the open slots.'));
        for (const work of preview.works) byId('preview').append(previewWork(work, game.photos));
        const earned = (preview.assignments || []).filter(a => a.earned).map(a => `${a.name} +${a.bonus}`);
        byId('preview').append(
            element('p', `Added works: ${preview.photoPoints} points · Assignment bonus ${preview.bonus}${earned.length ? ` (${earned.join(', ')})` : ''}`),
            element('p', `Projected exhibition: ${preview.existingPoints} existing + ${preview.photoPoints} added + ${preview.bonus} bonus = ${preview.total} points · ${preview.award}`),
            button('Accept suggestion', () => act({kind:'accept', signature:preview.signature}), closed),
            button('Discard', () => act({kind:'discard'}), closed),
        );
    }

    byId('result').textContent = game.result ? `${game.result.award} · ${game.result.photoPoints} photograph points + ${game.result.bonus} assignment points = ${game.result.total}` : '';
}
