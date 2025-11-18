const API_URL = "/api/todos";
const todosEl = document.getElementById("todos");
const formEl = document.getElementById("todo-form");
const refreshBtn = document.getElementById("refresh-btn");
const template = document.getElementById("todo-template");
const toastEl = document.getElementById("toast");
const tabButtons = document.querySelectorAll(".tab-button");
const searchInput = document.getElementById("search-input");

let todos = [];
let activeTab = "pending";
let searchTerm = "";
let searchDebounce;

async function fetchTodos(tab = activeTab) {
  try {
    const params = new URLSearchParams();
    if (!searchTerm.trim()) {
      params.set("completed", tab === "completed" ? "true" : "false");
    }
    if (searchTerm.trim()) {
      params.set("q", searchTerm.trim());
    }
    const query = `?${params.toString()}`;

    const res = await fetch(`${API_URL}${query}`);
    if (!res.ok) throw new Error("Falha ao buscar tarefas");
    const data = await res.json();
    const list = Array.isArray(data) ? data : [];
    todos = list
      .map(normalizeTodo)
      .filter(Boolean);
    renderTodos();
  } catch (err) {
    notify(err.message, true);
  }
}

function renderTodos() {
  todosEl.innerHTML = "";
  const list = Array.isArray(todos) ? todos : [];

  if (list.length === 0) {
    const empty = document.createElement("div");
    empty.className = "card";
    empty.innerHTML =
      activeTab === "completed"
        ? "Nenhuma tarefa concluída ainda."
        : "Você ainda não possui tarefas pendentes. Que tal criar a primeira?";
    todosEl.appendChild(empty);
    return;
  }

  const frag = document.createDocumentFragment();
  list.forEach((todo) => {
    if (!todo) {
      return;
    }
    const node = template.content.cloneNode(true);
    const card = node.querySelector(".todo-card");
    card.dataset.id = todo.id;
    card.classList.toggle("completed", todo.completed);

    node.querySelector(".todo-title").textContent = todo.title;
    node.querySelector(".todo-details").textContent = todo.details || "Sem detalhes";
    node.querySelector(".status-pill").textContent = todo.completed ? "Concluída" : "Pendente";

    const labelsContainer = node.querySelector(".todo-labels");
    renderLabels(labelsContainer, todo.labels);

    node.querySelector(".toggle").textContent = todo.completed ? "Reabrir" : "Concluir";
    node.querySelector(".toggle").addEventListener("click", () => toggleTodo(todo));

    node.querySelector(".edit").addEventListener("click", () => editTodo(todo));
    node.querySelector(".delete").addEventListener("click", () => deleteTodo(todo));

    frag.appendChild(node);
  });

  todosEl.appendChild(frag);
}

formEl.addEventListener("submit", async (event) => {
  event.preventDefault();
  const formData = new FormData(formEl);
  const title = formData.get("title").trim();
  const details = formData.get("details").trim();
  const labels = parseLabelInput(formData.get("labels"));

  if (!title) {
    notify("Informe um título", true);
    return;
  }

  setFormDisabled(true);
  try {
    const res = await fetch(API_URL, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title, details, labels }),
    });
    if (!res.ok) throw new Error("Erro ao criar tarefa");
    await res.json();
    await fetchTodos();
    formEl.reset();
    notify("Tarefa criada com sucesso!");
  } catch (err) {
    notify(err.message, true);
  } finally {
    setFormDisabled(false);
  }
});

refreshBtn.addEventListener("click", () => fetchTodos());

tabButtons.forEach((button) => {
  button.addEventListener("click", () => setActiveTab(button.dataset.tab));
});

searchInput.addEventListener("input", (event) => {
  searchTerm = event.target.value || "";
  if (searchDebounce) {
    clearTimeout(searchDebounce);
  }
  searchDebounce = setTimeout(() => {
    fetchTodos();
  }, 300);
});

function setActiveTab(tab) {
  if (tab === activeTab) return;
  activeTab = tab;
  tabButtons.forEach((btn) => {
    const isActive = btn.dataset.tab === activeTab;
    btn.classList.toggle("active", isActive);
    btn.setAttribute("aria-selected", String(isActive));
  });
  fetchTodos();
}

async function toggleTodo(todo) {
  const updated = { ...todo, completed: !todo.completed, labels: todo.labels || [] };
  await persistTodo(updated, todo.id);
}

async function editTodo(todo) {
  const newTitle = prompt("Editar título", todo.title);
  if (newTitle === null) return;
  const trimmedTitle = newTitle.trim();
  if (!trimmedTitle) {
    notify("O título não pode ficar em branco", true);
    return;
  }
  const newDetails = prompt("Editar detalhes", todo.details || "");
  if (newDetails === null) return;
  const labelPrompt = prompt("Editar labels (separe por vírgulas)", (todo.labels || []).join(", "));
  if (labelPrompt === null) return;
  const labels = parseLabelInput(labelPrompt);
  await persistTodo({ ...todo, title: trimmedTitle, details: newDetails, labels }, todo.id);
}

async function deleteTodo(todo) {
  const confirmed = confirm(`Excluir "${todo.title}"?`);
  if (!confirmed) return;
  try {
    const res = await fetch(`${API_URL}/${todo.id}`, { method: "DELETE" });
    if (!res.ok) throw new Error("Não foi possível excluir");
    await fetchTodos();
    notify("Tarefa removida");
  } catch (err) {
    notify(err.message, true);
  }
}

async function persistTodo(payload, id) {
  try {
    const normalizedPayload = {
      ...payload,
      labels: Array.isArray(payload.labels) ? payload.labels : [],
    };
    const res = await fetch(`${API_URL}/${id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(normalizedPayload),
    });
    if (!res.ok) throw new Error("Não foi possível atualizar a tarefa");
    await res.json();
    await fetchTodos();
    notify("Tarefa atualizada");
  } catch (err) {
    notify(err.message, true);
  }
}

function setFormDisabled(disabled) {
  [...formEl.elements].forEach((element) => {
    element.disabled = disabled;
  });
}

function notify(message, isError = false) {
  toastEl.textContent = message;
  toastEl.style.background = isError ? "rgba(239, 68, 68, 0.9)" : "rgba(15, 23, 42, 0.9)";
  toastEl.classList.add("show");
  clearTimeout(notify.timer);
  notify.timer = setTimeout(() => toastEl.classList.remove("show"), 2500);
}

function parseLabelInput(value) {
  if (!value) return [];
  return value
    .split(",")
    .map((label) => label.trim())
    .filter(Boolean);
}

function renderLabels(container, labels = []) {
  container.innerHTML = "";
  if (!labels || labels.length === 0) {
    return;
  }
  labels.forEach((label) => {
    const chip = document.createElement("span");
    chip.className = "label-chip";
    chip.textContent = label;
    container.appendChild(chip);
  });
}

function normalizeTodo(todo) {
  if (!todo || typeof todo !== "object") {
    return null;
  }
  const labels = Array.isArray(todo.labels)
    ? todo.labels.filter(Boolean)
    : [];
  return {
    ...todo,
    labels,
  };
}

fetchTodos();
