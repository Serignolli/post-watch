// Detecta o SO do visitante para destacar o download certo.
function detectOS() {
  const ua = navigator.userAgent;
  const platform = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || "";
  if (/win/i.test(platform) || /Windows/.test(ua)) return "windows";
  if (/mac/i.test(platform) || /Mac OS X/.test(ua)) return "mac";
  if (/linux/i.test(platform) && !/Android/.test(ua)) return "linux";
  return null;
}

const os = detectOS();
const hero = document.getElementById("heroDownload");
const heroLabel = document.getElementById("heroDownloadLabel");

if (os === "mac") {
  // O navegador não informa a arquitetura de forma confiável (Intel x Apple Silicon),
  // então destacamos as duas opções e deixamos o usuário escolher.
  document.querySelectorAll('.dl a[data-os^="mac"]').forEach((a) => a.classList.add("current"));
  hero.href = "#download";
  heroLabel.textContent = "Baixar para macOS";
} else if (os) {
  const link = document.querySelector(`.dl a[data-os="${os}"]`);
  link.classList.add("current");
  hero.href = link.href;
  heroLabel.textContent = os === "windows" ? "Baixar para Windows" : "Baixar para Linux";
}

// Modal de apoio: aparece no primeiro download e nunca mais.
// Sem localStorage (aba anônima, bloqueio) o site segue funcionando: mostra no máximo uma vez por visita.
const STORE_SUPPORT = "portwatch:support-shown";
const support = document.getElementById("support");
let supportShown = false;

function wasShown() {
  try { return localStorage.getItem(STORE_SUPPORT) === "1"; } catch { return supportShown; }
}
function markShown() {
  supportShown = true;
  try { localStorage.setItem(STORE_SUPPORT, "1"); } catch { /* armazenamento indisponível */ }
}

document.addEventListener("click", (e) => {
  const link = e.target.closest('a[href*="/releases/latest/download/"]');
  if (!link || supportShown || wasShown()) return;
  markShown();
  // Não bloqueia o download: o navegador segue o link e o modal abre logo depois.
  setTimeout(() => support.showModal(), 400);
});

document.getElementById("supportClose").addEventListener("click", () => support.close());
support.addEventListener("click", (e) => {
  if (e.target === support) support.close(); // clique no fundo escuro
});

document.querySelectorAll(".copy").forEach((btn) => {
  btn.addEventListener("click", async () => {
    const text = document.getElementById(btn.dataset.copy).innerText.replace(/^\$ /gm, "");
    try {
      await navigator.clipboard.writeText(text);
      btn.textContent = "copiado!";
    } catch {
      btn.textContent = "erro";
    }
    setTimeout(() => (btn.textContent = "copiar"), 1500);
  });
});
