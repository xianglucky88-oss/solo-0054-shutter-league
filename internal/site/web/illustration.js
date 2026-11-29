import {element} from './dom.js';

// All previews are drawn on the original 180x64 grid, then scaled by CSS. Pixel
// centres therefore never move, so a zoomed page reports the same visibility.
export const FRAME_WIDTH = 180;
export const FRAME_HEIGHT = 64;

function paint(context, shape) {
    context.fillStyle = shape.color;
    if (shape.kind === 'circle') {
        context.beginPath();
        context.arc(shape.x, shape.y, shape.r, 0, Math.PI * 2);
        context.fill();
        return;
    }
    context.fillRect(shape.x, shape.y, shape.w, shape.h);
}

// outlinePath mirrors the two ellipses the server counts as the subject outline.
function outlinePath(context, distance) {
    const size = 22 - 2 * distance;
    context.beginPath();
    context.ellipse(86, 39, size * 1.8, size * .6, -.1, 0, Math.PI * 2);
    context.ellipse(90 + size, 33, size * .48, size * .45, 0, 0, Math.PI * 2);
}

// drawScene paints the whole original frame: background, subject outline and the
// near-camera foreground. Only foreground can cover the subject.
function drawScene(context, scene) {
    for (const shape of scene.background) paint(context, shape);
    outlinePath(context, scene.distance);
    context.fillStyle = scene.subject.color;
    context.fill();
    for (const shape of scene.foreground) paint(context, shape);
}

function canvasFor() {
    const canvas = element('canvas');
    canvas.className = 'subject-preview';
    canvas.width = FRAME_WIDTH;
    canvas.height = FRAME_HEIGHT;
    canvas.setAttribute('aria-hidden', 'true');
    return canvas;
}

// framedFor paints what a lens takes in: the viewport is stretched over the full
// preview and everything outside it is cut away, so the telephoto shows the
// narrowest slice of the reserve.
export function framedFor(scene, viewport) {
    const canvas = canvasFor();
    const context = canvas.getContext('2d');
    const full = document.createElement('canvas');
    full.width = FRAME_WIDTH;
    full.height = FRAME_HEIGHT;
    drawScene(full.getContext('2d'), scene);
    context.imageSmoothingEnabled = false;
    context.drawImage(full, viewport.x, viewport.y, viewport.w, viewport.h, 0, 0, FRAME_WIDTH, FRAME_HEIGHT);
    return canvas;
}

// cropFor reconstructs the exact frame of a past exposure, including the lens.
export function cropFor(photo) {
    return framedFor({
        background: photo.background,
        foreground: photo.foreground,
        distance: photo.appearance.distance,
        subject: photo.appearance.subject,
    }, photo.viewport);
}
