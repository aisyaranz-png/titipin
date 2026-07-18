// Titipin — client logic. Vanilla JS, no build step, talks to the Go API.
(() => {
  const API = "/api/listings";

  const state = {
    listings: [],
    category: "semua",
    status: "",
    query: "",
    editingId: null,
    pendingDeleteId: null,
    searchDebounce: null,
  };

  // ---------- DOM refs ----------
  const grid = document.getElementById("listingGrid");
  const emptyState = document.getElementById("emptyState");
  const liveCount = document.getElementById("liveCount");
  const tabsEl = document.getElementById("categoryTabs");
  const searchInput = document.getElementById("searchInput");
  const statusFilter = document.getElementById("statusFilter");

  const modalOverlay = document.getElementById("modalOverlay");
  const modalTitle = document.getElementById("modalTitle");
  const form = document.getElementById("listingForm");
  const formError = document.getElementById("formError");
  const categoryPills = document.getElementById("categoryPills");
  const statusPills = document.getElementById("statusPills");

  const confirmOverlay = document.getElementById("confirmOverlay");
  const toastStack = document.getElementById("toastStack");

  const fields = {
    id: document.getElementById("fieldId"),
    title: document.getElementById("fieldTitle"),
    description: document.getElementById("fieldDescription"),
    price: document.getElementById("fieldPrice"),
    unit: document.getElementById("fieldUnit"),
    location: document.getElementById("fieldLocation"),
    deadline: document.getElementById("fieldDeadline"),
    provider: document.getElementById("fieldProvider"),
    contact: document.getElementById("fieldContact"),
  };

  const CATEGORY_LABEL = { jastip: "Jastip", tugas: "Bantuan Tugas", sewa: "Sewa Jasa" };
  const STATUS_LABEL = { buka: "Buka", penuh: "Penuh", tutup: "Tutup" };

  // ---------- helpers ----------
  const rupiah = (n) => "Rp " + Number(n || 0).toLocaleString("id-ID");

  function toast(message, type = "success") {
    const el = document.createElement("div");
    el.className = `toast ${type}`;
    el.textContent = message;
    toastStack.appendChild(el);
    setTimeout(() => {
      el.style.opacity = "0";
      el.style.transform = "translateX(30px)";
      el.style.transition = "all .2s ease";
      setTimeout(() => el.remove(), 200);
    }, 2600);
  }

  function escapeHTML(str) {
    const div = document.createElement("div");
    div.textContent = str ?? "";
    return div.innerHTML;
  }

  // ---------- API calls ----------
  async function apiList() {
    const params = new URLSearchParams();
    if (state.category && state.category !== "semua") params.set("category", state.category);
    if (state.status) params.set("status", state.status);
    if (state.query) params.set("q", state.query);
    const res = await fetch(`${API}?${params.toString()}`);
    if (!res.ok) throw new Error("Gagal memuat listing");
    return res.json();
  }

  async function apiCreate(payload) {
    const res = await fetch(API, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    if (!res.ok) throw await parseApiError(res);
    return res.json();
  }

  async function apiUpdate(id, payload) {
    const res = await fetch(`${API}/${id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    if (!res.ok) throw await parseApiError(res);
    return res.json();
  }

  async function apiDelete(id) {
    const res = await fetch(`${API}/${id}`, { method: "DELETE" });
    if (!res.ok && res.status !== 204) throw await parseApiError(res);
  }

  async function apiStats() {
    const res = await fetch("/api/stats");
    if (!res.ok) throw new Error("Gagal memuat statistik");
    return res.json();
  }

  async function parseApiError(res) {
    try {
      const data = await res.json();
      return new Error(data.error || "Terjadi kesalahan");
    } catch {
      return new Error("Terjadi kesalahan tak terduga");
    }
  }

  // ---------- render ----------
  function renderCard(l) {
    const meta = [];
    if (l.location) meta.push(`📍 ${escapeHTML(l.location)}`);
    if (l.deadline) meta.push(`⏰ Deadline ${escapeHTML(l.deadline)}`);
    meta.push(`👤 ${escapeHTML(l.provider)}`);
    meta.push(`💬 ${escapeHTML(l.contact)}`);

    return `
      <article class="card" data-category="${l.category}" data-id="${l.id}">
        <div class="card-tape"></div>
        <div class="card-head">
          <span class="card-cat">${CATEGORY_LABEL[l.category] || l.category}</span>
          <span class="stamp ${l.status}">${STATUS_LABEL[l.status] || l.status}</span>
        </div>
        <h3 class="card-title">${escapeHTML(l.title)}</h3>
        <p class="card-desc">${escapeHTML(l.description) || "Belum ada deskripsi."}</p>
        <div class="card-meta">${meta.map((m) => `<span>${m}</span>`).join("")}</div>
        <hr class="ticket-divider" />
        <div class="card-foot">
          <span class="price">${rupiah(l.price)} <small>${escapeHTML(l.unit || "")}</small></span>
          <div class="card-actions">
            <button class="icon-btn" data-action="edit" data-id="${l.id}" aria-label="Edit listing" title="Edit">✎</button>
            <button class="icon-btn danger" data-action="delete" data-id="${l.id}" aria-label="Hapus listing" title="Hapus">🗑</button>
          </div>
        </div>
      </article>
    `;
  }

  function render() {
    if (state.listings.length === 0) {
      grid.innerHTML = "";
      emptyState.classList.remove("hidden");
      return;
    }
    emptyState.classList.add("hidden");
    grid.innerHTML = state.listings.map(renderCard).join("");
  }

  async function refreshList() {
    try {
      state.listings = await apiList();
      render();
    } catch (err) {
      toast(err.message, "error");
    }
  }

  async function refreshStats() {
    try {
      const stats = await apiStats();
      liveCount.textContent = stats.buka ?? 0;
      document.querySelectorAll("[data-stat]").forEach((el) => {
        const key = el.getAttribute("data-stat");
        el.textContent = stats[key] ?? 0;
      });
    } catch {
      /* stats are non-critical */
    }
  }

  async function refreshAll() {
    await Promise.all([refreshList(), refreshStats()]);
  }

  // ---------- tabs / filters ----------
  tabsEl.addEventListener("click", (e) => {
    const btn = e.target.closest(".tab");
    if (!btn) return;
    tabsEl.querySelectorAll(".tab").forEach((t) => t.classList.remove("is-active"));
    btn.classList.add("is-active");
    state.category = btn.dataset.category;
    refreshList();
  });

  searchInput.addEventListener("input", (e) => {
    clearTimeout(state.searchDebounce);
    state.searchDebounce = setTimeout(() => {
      state.query = e.target.value.trim();
      refreshList();
    }, 280);
  });

  statusFilter.addEventListener("change", (e) => {
    state.status = e.target.value;
    refreshList();
  });

  // ---------- card actions (event delegation) ----------
  grid.addEventListener("click", (e) => {
    const btn = e.target.closest(".icon-btn");
    if (!btn) return;
    const id = btn.dataset.id;
    if (btn.dataset.action === "edit") openEditModal(id);
    if (btn.dataset.action === "delete") openConfirmDelete(id);
  });

  // ---------- modal: create / edit ----------
  function selectPill(container, value) {
    container.querySelectorAll(".pill").forEach((p) => {
      p.classList.toggle("is-selected", p.dataset.value === value);
    });
  }

  categoryPills.addEventListener("click", (e) => {
    const pill = e.target.closest(".pill");
    if (!pill) return;
    selectPill(categoryPills, pill.dataset.value);
  });

  statusPills.addEventListener("click", (e) => {
    const pill = e.target.closest(".pill");
    if (!pill) return;
    selectPill(statusPills, pill.dataset.value);
  });

  function resetForm() {
    form.reset();
    fields.id.value = "";
    formError.classList.add("hidden");
    selectPill(categoryPills, "jastip");
    selectPill(statusPills, "buka");
    state.editingId = null;
  }

  function openCreateModal() {
    resetForm();
    modalTitle.textContent = "Tempel Listing Baru";
    document.getElementById("submitBtn").textContent = "Tempel Listing";
    modalOverlay.classList.remove("hidden");
    fields.title.focus();
  }

  function openEditModal(id) {
    const l = state.listings.find((x) => x.id === id);
    if (!l) return;
    resetForm();
    state.editingId = id;
    fields.id.value = id;
    fields.title.value = l.title;
    fields.description.value = l.description || "";
    fields.price.value = l.price;
    fields.unit.value = l.unit || "";
    fields.location.value = l.location || "";
    fields.deadline.value = l.deadline || "";
    fields.provider.value = l.provider;
    fields.contact.value = l.contact;
    selectPill(categoryPills, l.category);
    selectPill(statusPills, l.status);
    modalTitle.textContent = "Edit Listing";
    document.getElementById("submitBtn").textContent = "Simpan Perubahan";
    modalOverlay.classList.remove("hidden");
    fields.title.focus();
  }

  function closeModal() {
    modalOverlay.classList.add("hidden");
  }

  document.getElementById("openCreateBtn").addEventListener("click", openCreateModal);
  document.getElementById("heroCreateBtn").addEventListener("click", openCreateModal);
  document.getElementById("emptyCreateBtn").addEventListener("click", openCreateModal);
  document.getElementById("modalCloseBtn").addEventListener("click", closeModal);
  document.getElementById("cancelBtn").addEventListener("click", closeModal);
  modalOverlay.addEventListener("click", (e) => {
    if (e.target === modalOverlay) closeModal();
  });

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    formError.classList.add("hidden");

    const category = categoryPills.querySelector(".is-selected")?.dataset.value || "jastip";
    const status = statusPills.querySelector(".is-selected")?.dataset.value || "buka";

    const payload = {
      category,
      status,
      title: fields.title.value,
      description: fields.description.value,
      price: Number(fields.price.value) || 0,
      unit: fields.unit.value,
      location: fields.location.value,
      deadline: fields.deadline.value,
      provider: fields.provider.value,
      contact: fields.contact.value,
    };

    const submitBtn = document.getElementById("submitBtn");
    submitBtn.disabled = true;

    try {
      if (state.editingId) {
        await apiUpdate(state.editingId, payload);
        toast("Listing berhasil diperbarui.", "success");
      } else {
        await apiCreate(payload);
        toast("Listing berhasil ditempel!", "success");
      }
      closeModal();
      refreshAll();
    } catch (err) {
      formError.textContent = err.message;
      formError.classList.remove("hidden");
    } finally {
      submitBtn.disabled = false;
    }
  });

  // ---------- delete confirm ----------
  function openConfirmDelete(id) {
    state.pendingDeleteId = id;
    confirmOverlay.classList.remove("hidden");
  }
  function closeConfirm() {
    confirmOverlay.classList.add("hidden");
    state.pendingDeleteId = null;
  }
  document.getElementById("confirmCancelBtn").addEventListener("click", closeConfirm);
  confirmOverlay.addEventListener("click", (e) => {
    if (e.target === confirmOverlay) closeConfirm();
  });
  document.getElementById("confirmDeleteBtn").addEventListener("click", async () => {
    if (!state.pendingDeleteId) return;
    try {
      await apiDelete(state.pendingDeleteId);
      toast("Listing dihapus.", "success");
      closeConfirm();
      refreshAll();
    } catch (err) {
      toast(err.message, "error");
      closeConfirm();
    }
  });

  // ---------- keyboard ----------
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      closeModal();
      closeConfirm();
    }
  });

  // ---------- init ----------
  refreshAll();
})();
