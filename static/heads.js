const grid = document.getElementById('grid');
const countEl = document.getElementById('count');
const addForm = document.getElementById('addForm');
const addEl = document.getElementById('addName');

async function load() {
    const r = await fetch('/heads/list');
    const names = await r.json();
    countEl.textContent = names.length;
    if (!names.length) {
        grid.innerHTML = '<p>No heads</p>';
        return;
    }
    grid.innerHTML = names.map(n =>
        '<div>' +
        '<img src="/avatar?name=' + encodeURIComponent(n) + '" alt="' + n + '" width="64" height="64">' +
        '<div>' + n + '</div>' +
        '</div>'
    ).join('');
}

addForm.addEventListener('submit', e => {
    e.preventDefault();
    const name = addEl.value.trim();
    if (!name) return;
    const img = new Image();
    img.onload = () => { addEl.value = ''; load(); };
    img.onerror = () => alert('Failed to fetch head');
    img.src = '/avatar?name=' + encodeURIComponent(name) + '&t=' + Date.now();
});

load();