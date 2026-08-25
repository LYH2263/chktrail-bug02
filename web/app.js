async function loadHealth() {
  const [h, s] = await Promise.all([
    fetch("/api/health").then(r => r.json()),
    fetch("/api/stats").then(r => r.json()),
  ]);
  document.getElementById("health").textContent =
    "node=" + h.NodeID + " ok=" + h.OK +
    " entries=" + s.EntriesTotal + " segments=" + s.SegmentsTotal +
    " sealed=" + s.SealedCount;
}

async function loadEntries() {
  const entries = await fetch("/api/entries").then(r => r.json());
  document.getElementById("entries").textContent =
    JSON.stringify(entries, null, 2);
}

async function loadSegments() {
  const segs = await fetch("/api/segments").then(r => r.json());
  document.getElementById("segments").textContent =
    JSON.stringify(segs, null, 2);
}

async function runVerify() {
  const rep = await fetch("/api/verify").then(r => r.json());
  document.getElementById("verifyOut").textContent =
    JSON.stringify(rep, null, 2);
}

document.getElementById("refresh").onclick = async () => {
  await loadHealth();
  await loadEntries();
  await loadSegments();
};
document.getElementById("verify").onclick = runVerify;

loadHealth();
loadEntries();
loadSegments();
