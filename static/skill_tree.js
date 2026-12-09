const graph = document.getElementById("skill-graph");
const canvas = graph.querySelector("canvas");
const context = canvas.getContext("2d");
const nodes = new Map(
    Array.from(graph.querySelectorAll("[data-code]"), node => [node.dataset.code, node])
);

function drawConnections() {
    if (!context) return;
    const frame = graph.getBoundingClientRect();
    const scale = window.devicePixelRatio || 1;
    canvas.width = Math.round(frame.width * scale);
    canvas.height = Math.round(frame.height * scale);
    context.scale(scale, scale);
    context.lineWidth = 1.6;

    for (const node of nodes.values()) {
        const to = node.getBoundingClientRect();
        for (const code of node.dataset.prerequisites.trim().split(/\s+/)) {
            const parent = nodes.get(code);
            if (!parent) continue;
            const from = parent.getBoundingClientRect();
            const x1 = from.left + from.width / 2 - frame.left;
            const y1 = from.bottom - frame.top;
            const x2 = to.left + to.width / 2 - frame.left;
            const y2 = to.top - frame.top;
            const middle = (y1 + y2) / 2;
            context.strokeStyle = node.hasAttribute("aria-current") ? "#a33259" : "#c79bad";
            context.beginPath();
            context.moveTo(x1, y1);
            context.bezierCurveTo(x1, middle, x2, middle, x2, y2);
            context.stroke();
        }
    }
}

drawConnections();
if (typeof ResizeObserver === "function") {
    new ResizeObserver(drawConnections).observe(graph);
}
window.addEventListener("resize", drawConnections);
