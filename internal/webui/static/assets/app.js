const state = {
  token: localStorage.getItem("wishlist_token") || "",
  currentUser: null,
  wishlists: [],
  selectedWishlistId: null,
  editingWishlistId: null,
  selectedWishlistToken: "",
  items: [],
  selectedItemId: null,
  publicToken: "",
  publicWishlist: null,
};

const refs = {
  authForm: document.getElementById("auth-form"),
  authEmail: document.getElementById("auth-email"),
  authPassword: document.getElementById("auth-password"),
  loginButton: document.getElementById("login-button"),
  logoutButton: document.getElementById("logout-button"),
  refreshAll: document.getElementById("refresh-all"),
  loadWishlists: document.getElementById("load-wishlists"),
  sessionBadge: document.getElementById("session-badge"),
  currentUser: document.getElementById("current-user"),
  tokenView: document.getElementById("token-view"),
  wishlistForm: document.getElementById("wishlist-form"),
  wishlistMode: document.getElementById("wishlist-mode"),
  wishlistEventName: document.getElementById("wishlist-event-name"),
  wishlistDescription: document.getElementById("wishlist-description"),
  wishlistEventDate: document.getElementById("wishlist-event-date"),
  wishlistReset: document.getElementById("wishlist-reset"),
  wishlistCount: document.getElementById("wishlist-count"),
  wishlistList: document.getElementById("wishlist-list"),
  selectedWishlistLabel: document.getElementById("selected-wishlist-label"),
  itemForm: document.getElementById("item-form"),
  itemMode: document.getElementById("item-mode"),
  itemName: document.getElementById("item-name"),
  itemDescription: document.getElementById("item-description"),
  itemProductURL: document.getElementById("item-product-url"),
  itemPriority: document.getElementById("item-priority"),
  itemReset: document.getElementById("item-reset"),
  itemCount: document.getElementById("item-count"),
  itemList: document.getElementById("item-list"),
  publicForm: document.getElementById("public-form"),
  publicToken: document.getElementById("public-token"),
  publicView: document.getElementById("public-view"),
  useSelectedToken: document.getElementById("use-selected-token"),
  clearStatus: document.getElementById("clear-status"),
  statusLog: document.getElementById("status-log"),
};

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function logStatus(title, payload) {
  const time = new Date().toLocaleTimeString();
  const text = typeof payload === "string" ? payload : JSON.stringify(payload, null, 2);
  refs.statusLog.textContent = `[${time}] ${title}\n${text}\n\n${refs.statusLog.textContent}`.trim();
}

async function api(path, { method = "GET", body, auth = false } = {}) {
  const headers = {};

  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  if (auth && state.token) {
    headers.Authorization = `Bearer ${state.token}`;
  }

  const response = await fetch(path, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  const text = await response.text();
  let data = null;

  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }

  if (!response.ok) {
    throw new Error(data?.error || `HTTP ${response.status}`);
  }

  return data;
}

function setSession(token, user) {
  state.token = token || "";
  state.currentUser = user || null;

  if (state.token) {
    localStorage.setItem("wishlist_token", state.token);
  } else {
    localStorage.removeItem("wishlist_token");
  }

  renderSession();
}

function renderSession() {
  refs.tokenView.value = state.token;

  if (!state.currentUser) {
    refs.sessionBadge.textContent = "Не авторизован";
    refs.currentUser.textContent = "Активной сессии нет";
    return;
  }

  refs.sessionBadge.textContent = "Авторизован";
  refs.currentUser.innerHTML = `
    <div><strong>ID:</strong> ${state.currentUser.id}</div>
    <div><strong>Email:</strong> ${escapeHtml(state.currentUser.email)}</div>
    <div><strong>Создан:</strong> ${escapeHtml(state.currentUser.created_at)}</div>
  `;
}

function renderWishlists() {
  refs.wishlistCount.textContent = `${state.wishlists.length} шт.`;

  if (!state.wishlists.length) {
    refs.wishlistList.className = "list empty";
    refs.wishlistList.textContent = state.token ? "Вишлистов пока нет." : "Войдите, чтобы загрузить вишлисты.";
    return;
  }

  refs.wishlistList.className = "list";
  refs.wishlistList.innerHTML = state.wishlists
    .map((wishlist) => `
      <div class="list-card ${wishlist.id === state.selectedWishlistId ? "selected" : ""}">
        <h4>${escapeHtml(wishlist.event_name)}</h4>
        <p>${escapeHtml(wishlist.description || "Без описания")}</p>
        <div class="meta-row">
          <span class="pill">Дата: ${escapeHtml(wishlist.event_date)}</span>
          <span class="pill">ID: ${wishlist.id}</span>
        </div>
        <div class="card-actions">
          <button class="button secondary" type="button" data-action="select-wishlist" data-id="${wishlist.id}">Выбрать</button>
          <button class="button secondary" type="button" data-action="edit-wishlist" data-id="${wishlist.id}">Редактировать</button>
          <button class="button secondary" type="button" data-action="use-public-token" data-token="${wishlist.public_token}">Открыть по токену</button>
          <button class="button danger" type="button" data-action="delete-wishlist" data-id="${wishlist.id}">Удалить</button>
        </div>
      </div>
    `)
    .join("");
}

function renderItems() {
  const wishlist = state.wishlists.find((entry) => entry.id === state.selectedWishlistId);

  if (!wishlist) {
    refs.selectedWishlistLabel.textContent = "Вишлист не выбран";
    refs.itemCount.textContent = "0 шт.";
    refs.itemList.className = "list empty";
    refs.itemList.textContent = "Сначала выберите вишлист.";
    return;
  }

  refs.selectedWishlistLabel.textContent = wishlist.event_name;
  refs.itemCount.textContent = `${state.items.length} шт.`;

  if (!state.items.length) {
    refs.itemList.className = "list empty";
    refs.itemList.textContent = "Подарков пока нет.";
    return;
  }

  refs.itemList.className = "list";
  refs.itemList.innerHTML = state.items
    .map((item) => `
      <div class="list-card ${item.id === state.selectedItemId ? "selected" : ""}">
        <h4>${escapeHtml(item.name)}</h4>
        <p>${escapeHtml(item.description || "Без описания")}</p>
        <div class="meta-row">
          <span class="pill">Приоритет: ${item.priority}</span>
          <span class="pill">${item.is_reserved ? "Забронирован" : "Доступен"}</span>
        </div>
        <div class="card-actions">
          <button class="button secondary" type="button" data-action="edit-item" data-id="${item.id}">Редактировать</button>
          <button class="button danger" type="button" data-action="delete-item" data-id="${item.id}">Удалить</button>
        </div>
      </div>
    `)
    .join("");
}

function renderPublicWishlist() {
  refs.publicToken.value = state.publicToken;

  if (!state.publicWishlist) {
    refs.publicView.className = "list empty";
    refs.publicView.textContent = "Введите публичный токен, чтобы посмотреть вишлист.";
    return;
  }

  refs.publicView.className = "list";
  refs.publicView.innerHTML = `
    <div class="list-card">
      <h3>${escapeHtml(state.publicWishlist.event_name)}</h3>
      <p>${escapeHtml(state.publicWishlist.description || "Без описания")}</p>
      <div class="meta-row">
        <span class="pill">Дата: ${escapeHtml(state.publicWishlist.event_date)}</span>
        <span class="pill">Подарков: ${state.publicWishlist.items.length}</span>
      </div>
    </div>
    ${state.publicWishlist.items.map((item) => `
      <div class="list-card">
        <h4>${escapeHtml(item.name)}</h4>
        <p>${escapeHtml(item.description || "Без описания")}</p>
        <div class="meta-row">
          <span class="pill">Приоритет: ${item.priority}</span>
          <span class="pill">${item.is_reserved ? "Забронирован" : "Доступен"}</span>
        </div>
        <div class="card-actions">
          ${item.is_reserved ? "" : `<button class="button primary" type="button" data-action="reserve-public-item" data-id="${item.id}">Забронировать</button>`}
        </div>
      </div>
    `).join("")}
  `;
}

async function fetchMe() {
  if (!state.token) {
    setSession("", null);
    return;
  }

  try {
    const data = await api("/me", { auth: true });
    setSession(state.token, data.user);
  } catch (error) {
    setSession("", null);
    logStatus("Ошибка сессии", error.message);
  }
}

async function fetchWishlists() {
  if (!state.token) {
    state.wishlists = [];
    state.selectedWishlistId = null;
    state.selectedWishlistToken = "";
    state.items = [];
    renderWishlists();
    renderItems();
    return;
  }

  const data = await api("/wishlists", { auth: true });
  state.wishlists = data.wishlists || [];

  if (!state.wishlists.some((entry) => entry.id === state.selectedWishlistId)) {
    state.selectedWishlistId = null;
    state.selectedWishlistToken = "";
    state.items = [];
  }

  renderWishlists();
  renderItems();
}

async function fetchItems() {
  if (!state.token || !state.selectedWishlistId) {
    state.items = [];
    renderItems();
    return;
  }

  const data = await api(`/wishlists/${state.selectedWishlistId}/items`, { auth: true });
  state.items = data.items || [];
  renderItems();
}

async function loadPublic(token) {
  state.publicToken = token;
  state.publicWishlist = await api(`/public/wishlists/${encodeURIComponent(token)}`);
  renderPublicWishlist();
}

function resetWishlistForm() {
  state.editingWishlistId = null;
  refs.wishlistForm.reset();
  refs.wishlistMode.textContent = "Режим создания";
}

function resetItemForm() {
  state.selectedItemId = null;
  refs.itemForm.reset();
  refs.itemPriority.value = "5";
  refs.itemMode.textContent = "Режим создания";
}

function fillWishlistForm(wishlist) {
  state.editingWishlistId = wishlist.id;
  refs.wishlistEventName.value = wishlist.event_name;
  refs.wishlistDescription.value = wishlist.description || "";
  refs.wishlistEventDate.value = wishlist.event_date;
  refs.wishlistMode.textContent = `Редактирование #${wishlist.id}`;
}

function fillItemForm(item) {
  state.selectedItemId = item.id;
  refs.itemName.value = item.name;
  refs.itemDescription.value = item.description || "";
  refs.itemProductURL.value = item.product_url || "";
  refs.itemPriority.value = String(item.priority);
  refs.itemMode.textContent = `Редактирование #${item.id}`;
}

refs.authForm.addEventListener("submit", async (event) => {
  event.preventDefault();

  try {
    const data = await api("/auth/register", {
      method: "POST",
      body: {
        email: refs.authEmail.value.trim(),
        password: refs.authPassword.value,
      },
    });
    setSession(data.token, data.user);
    await fetchWishlists();
    logStatus("Регистрация", data);
  } catch (error) {
    logStatus("Ошибка регистрации", error.message);
  }
});

refs.loginButton.addEventListener("click", async () => {
  try {
    const data = await api("/auth/login", {
      method: "POST",
      body: {
        email: refs.authEmail.value.trim(),
        password: refs.authPassword.value,
      },
    });
    setSession(data.token, data.user);
    await fetchWishlists();
    logStatus("Вход", data);
  } catch (error) {
    logStatus("Ошибка входа", error.message);
  }
});

refs.logoutButton.addEventListener("click", () => {
  setSession("", null);
  state.wishlists = [];
  state.selectedWishlistId = null;
  state.editingWishlistId = null;
  state.selectedWishlistToken = "";
  state.items = [];
  state.selectedItemId = null;
  state.publicToken = "";
  state.publicWishlist = null;
  resetWishlistForm();
  resetItemForm();
  renderWishlists();
  renderItems();
  renderPublicWishlist();
  logStatus("Выход", "Сессия очищена");
});

refs.refreshAll.addEventListener("click", async () => {
  try {
    await fetchMe();
    await fetchWishlists();
    await fetchItems();
    if (state.publicToken) {
      await loadPublic(state.publicToken);
    }
    logStatus("Обновление", "Данные обновлены");
  } catch (error) {
    logStatus("Ошибка обновления", error.message);
  }
});

refs.loadWishlists.addEventListener("click", async () => {
  try {
    await fetchWishlists();
    if (state.selectedWishlistId) {
      await fetchItems();
    }
    logStatus("Вишлисты загружены", state.wishlists);
  } catch (error) {
    logStatus("Ошибка загрузки вишлистов", error.message);
  }
});

refs.wishlistForm.addEventListener("submit", async (event) => {
  event.preventDefault();

  try {
    const isEdit = Boolean(state.editingWishlistId);
    const data = await api(isEdit ? `/wishlists/${state.editingWishlistId}` : "/wishlists", {
      method: isEdit ? "PUT" : "POST",
      auth: true,
      body: {
        event_name: refs.wishlistEventName.value.trim(),
        description: refs.wishlistDescription.value.trim(),
        event_date: refs.wishlistEventDate.value,
      },
    });

    if (isEdit) {
      logStatus("Вишлист обновлен", data);
    } else {
      state.selectedWishlistId = data.id;
      state.selectedWishlistToken = data.public_token;
      logStatus("Вишлист создан", data);
    }

    resetWishlistForm();
    await fetchWishlists();
    if (state.selectedWishlistId) {
      await fetchItems();
    }
  } catch (error) {
    logStatus("Ошибка сохранения вишлиста", error.message);
  }
});

refs.wishlistReset.addEventListener("click", () => {
  resetWishlistForm();
});

refs.itemForm.addEventListener("submit", async (event) => {
  event.preventDefault();

  if (!state.selectedWishlistId) {
    logStatus("Ошибка сохранения подарка", "Сначала выберите вишлист");
    return;
  }

  try {
    const isEdit = Boolean(state.selectedItemId);
    const data = await api(
      isEdit
        ? `/wishlists/${state.selectedWishlistId}/items/${state.selectedItemId}`
        : `/wishlists/${state.selectedWishlistId}/items`,
      {
        method: isEdit ? "PUT" : "POST",
        auth: true,
        body: {
          name: refs.itemName.value.trim(),
          description: refs.itemDescription.value.trim(),
          product_url: refs.itemProductURL.value.trim(),
          priority: Number(refs.itemPriority.value),
        },
      }
    );

    resetItemForm();
    await fetchItems();
    logStatus(isEdit ? "Подарок обновлен" : "Подарок создан", data);
  } catch (error) {
    logStatus("Ошибка сохранения подарка", error.message);
  }
});

refs.itemReset.addEventListener("click", () => {
  resetItemForm();
});

refs.publicForm.addEventListener("submit", async (event) => {
  event.preventDefault();

  try {
    await loadPublic(refs.publicToken.value.trim());
    logStatus("Публичный вишлист", state.publicWishlist);
  } catch (error) {
    state.publicWishlist = null;
    renderPublicWishlist();
    logStatus("Ошибка загрузки публичного вишлиста", error.message);
  }
});

refs.useSelectedToken.addEventListener("click", async () => {
  if (!state.selectedWishlistToken) {
    logStatus("Публичный токен", "Сначала выберите вишлист");
    return;
  }

  try {
    await loadPublic(state.selectedWishlistToken);
    logStatus("Публичный вишлист", state.publicWishlist);
  } catch (error) {
    logStatus("Ошибка загрузки публичного вишлиста", error.message);
  }
});

refs.clearStatus.addEventListener("click", () => {
  refs.statusLog.textContent = "Журнал очищен.";
});

refs.wishlistList.addEventListener("click", async (event) => {
  const button = event.target.closest("button");
  if (!button) {
    return;
  }

  const action = button.dataset.action;
  const id = Number(button.dataset.id);

  try {
    if (action === "select-wishlist") {
      state.selectedWishlistId = id;
      const wishlist = state.wishlists.find((entry) => entry.id === id);
      state.selectedWishlistToken = wishlist ? wishlist.public_token : "";
      resetItemForm();
      await fetchItems();
      renderWishlists();
      return;
    }

    if (action === "edit-wishlist") {
      const wishlist = state.wishlists.find((entry) => entry.id === id);
      if (!wishlist) {
        return;
      }
      state.selectedWishlistId = id;
      state.selectedWishlistToken = wishlist.public_token;
      fillWishlistForm(wishlist);
      await fetchItems();
      renderWishlists();
      return;
    }

    if (action === "use-public-token") {
      await loadPublic(button.dataset.token || "");
      logStatus("Публичный вишлист", state.publicWishlist);
      return;
    }

    if (action === "delete-wishlist") {
      await api(`/wishlists/${id}`, { method: "DELETE", auth: true });
      if (state.selectedWishlistId === id) {
        state.selectedWishlistId = null;
        state.selectedWishlistToken = "";
        state.items = [];
      }
      if (state.editingWishlistId === id) {
        resetWishlistForm();
      }
      await fetchWishlists();
      renderItems();
      logStatus("Вишлист удален", { id });
    }
  } catch (error) {
    logStatus("Ошибка действия с вишлистом", error.message);
  }
});

refs.itemList.addEventListener("click", async (event) => {
  const button = event.target.closest("button");
  if (!button) {
    return;
  }

  const action = button.dataset.action;
  const id = Number(button.dataset.id);

  try {
    if (action === "edit-item") {
      const item = state.items.find((entry) => entry.id === id);
      if (!item) {
        return;
      }
      fillItemForm(item);
      renderItems();
      return;
    }

    if (action === "delete-item") {
      await api(`/wishlists/${state.selectedWishlistId}/items/${id}`, { method: "DELETE", auth: true });
      if (state.selectedItemId === id) {
        resetItemForm();
      }
      await fetchItems();
      logStatus("Подарок удален", { id });
    }
  } catch (error) {
    logStatus("Ошибка действия с подарком", error.message);
  }
});

refs.publicView.addEventListener("click", async (event) => {
  const button = event.target.closest("button");
  if (!button || button.dataset.action !== "reserve-public-item") {
    return;
  }

  try {
    await api(`/public/wishlists/${encodeURIComponent(state.publicToken)}/items/${button.dataset.id}/reserve`, {
      method: "POST",
    });
    await loadPublic(state.publicToken);
    if (state.selectedWishlistId) {
      await fetchItems();
    }
    logStatus("Подарок забронирован", { id: Number(button.dataset.id) });
  } catch (error) {
    logStatus("Ошибка бронирования", error.message);
  }
});

async function bootstrap() {
  renderSession();
  renderWishlists();
  renderItems();
  renderPublicWishlist();
  await fetchMe();
  await fetchWishlists();
}

bootstrap().catch((error) => logStatus("Ошибка запуска", error.message));
