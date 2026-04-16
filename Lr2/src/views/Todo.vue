<template>
  <div class="row g-3">
    <div class="col-12 col-lg-4">
      <div class="card">
        <div class="card-header">
          <div class="d-flex gap-2">
            <input
              v-model.trim="newNoteTitle"
              @keyup.enter="createNote"
              class="form-control"
              placeholder="Название новой заметки..."
            />
            <button class="btn btn-primary" @click="createNote">
              <i class="bi bi-plus-lg"></i>
            </button>
          </div>
        </div>

        <div
          class="list-group list-group-flush"
          style="max-height: 60vh; overflow-y: auto"
        >
          <div
            v-for="note in notes"
            :key="note.id"
            class="list-group-item list-group-item-action d-flex justify-content-between align-items-center"
            :class="{ active: currentNote?.id === note.id }"
            @click="selectNote(note.id)"
          >
            <div class="text-truncate" style="max-width: 200px">
              <strong>{{ note.title }}</strong>
              <div class="text-muted small">{{ note.todos.length }} задач</div>
            </div>

            <div class="btn-group btn-group-sm">
              <button
                class="btn btn-outline-danger"
                @click.stop="confirmDeleteNote(note.id)"
                title="Удалить заметку"
              >
                <i class="bi bi-trash"></i>
              </button>
            </div>
          </div>

          <div v-if="notes.length === 0" class="p-3 text-muted text-center">
            Заметок пока нет. Создайте первую.
          </div>
        </div>
      </div>

      <div class="mt-3 d-flex justify-content-between">
        <button
          class="btn btn-outline-secondary"
          @click="exportNotes"
          :disabled="notes.length === 0"
        >
          <i class="bi bi-download"></i> Экспорт
        </button>
        <button
          class="btn btn-outline-danger"
          @click="confirmClearAll"
          :disabled="notes.length === 0"
        >
          <i class="bi bi-trash"></i> Очистить всё
        </button>
      </div>
    </div>

    <div class="col-12 col-lg-8">
      <div v-if="currentNote" class="card">
        <div
          class="card-header d-flex justify-content-between align-items-center"
        >
          <div class="d-flex align-items-center gap-3">
            <input
              v-model.trim="currentNote.title"
              class="form-control"
              style="width: auto; min-width: 200px"
              placeholder="Название заметки"
            />
            <span class="badge bg-primary rounded-pill">
              {{ currentNote.todos.length }} задач
            </span>
          </div>

          <div class="d-flex gap-2">
            <button class="btn btn-success btn-sm" @click="saveNotes">
              <i class="bi bi-save"></i> Сохранить
            </button>
          </div>
        </div>

        <div class="card-body">
          <div class="mb-4">
            <label class="form-label">Добавить задачу</label>
            <div class="input-group">
              <input
                v-model.trim="newTodoText"
                @keyup.enter="addTodo"
                type="text"
                class="form-control"
                placeholder="Текст новой задачи..."
              />
              <button class="btn btn-primary" @click="addTodo">
                <i class="bi bi-plus-lg"></i> Добавить
              </button>
            </div>
          </div>

          <div v-if="currentNote.todos.length > 0">
            <ul class="list-group">
              <li
                v-for="(todo, index) in currentNote.todos"
                :key="todo.id"
                class="list-group-item d-flex align-items-center gap-3"
              >
                <div class="form-check">
                  <input
                    class="form-check-input"
                    type="checkbox"
                    v-model="todo.done"
                    :id="'todo-' + todo.id"
                  />
                </div>

                <div class="flex-grow-1">
                  <input
                    v-model.trim="todo.text"
                    @input="saveNotes"
                    class="form-control todo-text"
                    :class="{
                      'text-decoration-line-through': todo.done,
                      'text-muted': todo.done,
                    }"
                    :placeholder="'Задача ' + (index + 1)"
                  />
                </div>

                <button
                  class="btn btn-outline-danger btn-sm"
                  @click="confirmDeleteTodo(todo.id)"
                  title="Удалить задачу"
                >
                  <i class="bi bi-x-lg"></i>
                </button>
              </li>
            </ul>
          </div>

          <div v-else class="alert alert-info mt-3">
            В этой заметке пока нет задач. Добавьте первую задачу выше.
          </div>
        </div>
      </div>

      <div v-else class="card p-5 text-center text-muted">
        <i class="bi bi-journal-text display-6 d-block mb-3"></i>
        <h5>Выберите заметку или создайте новую</h5>
        <p class="small mt-2">
          Заметки автоматически сохраняются при изменении
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue';
import Swal from 'sweetalert2';

function uid() {
  return Date.now().toString(36) + Math.random().toString(36).substr(2);
}

const STORAGE_KEY = 'todo_notes_v2';
const newNoteTitle = ref('');
const newTodoText = ref('');
const selectedNoteId = ref(null);

function loadNotes() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      return parsed;
    }
  } catch (e) {
    console.warn('Ошибка загрузки заметок:', e);
  }

  return [
    {
      id: uid(),
      title: 'Пример заметки',
      todos: [
        { id: uid(), text: 'Первая задача', done: false },
        { id: uid(), text: 'Вторая задача', done: true },
      ],
    },
  ];
}

const notes = ref(loadNotes());

const currentNote = computed(
  () => notes.value.find((note) => note.id === selectedNoteId.value) || null
);

watch(
  () => notes.value,
  (newNotes) => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(newNotes));
    } catch (e) {
      console.error('Ошибка сохранения:', e);
    }
  },
  { deep: true }
);

if (notes.value.length > 0 && !selectedNoteId.value) {
  selectedNoteId.value = notes.value[0].id;
}

function createNote() {
  const title = newNoteTitle.value.trim() || 'Новая заметка';
  const newNote = {
    id: uid(),
    title,
    todos: [],
  };

  notes.value.unshift(newNote);
  selectedNoteId.value = newNote.id;
  newNoteTitle.value = '';
}

function selectNote(id) {
  selectedNoteId.value = id;
}

async function confirmDeleteNote(id) {
  const note = notes.value.find((n) => n.id === id);
  if (!note) return;

  const result = await Swal.fire({
    title: `Удалить заметку "${note.title}"?`,
    text: 'Это действие нельзя отменить',
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Удалить',
    cancelButtonText: 'Отмена',
  });

  if (result.isConfirmed) {
    const index = notes.value.findIndex((n) => n.id === id);
    if (index > -1) {
      notes.value.splice(index, 1);

      if (notes.value.length > 0) {
        selectedNoteId.value = notes.value[0].id;
      } else {
        selectedNoteId.value = null;
      }
    }
  }
}

async function confirmDeleteTodo(todoId) {
  if (!currentNote.value) return;

  const result = await Swal.fire({
    title: 'Удалить задачу?',
    text: 'Это действие нельзя отменить',
    icon: 'question',
    showCancelButton: true,
    confirmButtonText: 'Удалить',
    cancelButtonText: 'Отмена',
  });

  if (result.isConfirmed) {
    const index = currentNote.value.todos.findIndex((t) => t.id === todoId);
    if (index > -1) {
      currentNote.value.todos.splice(index, 1);
    }
  }
}

function addTodo() {
  if (!currentNote.value) return;

  const text = newTodoText.value.trim();
  if (!text) return;

  currentNote.value.todos.push({
    id: uid(),
    text,
    done: false,
  });

  newTodoText.value = '';
}

function saveNotes() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(notes.value));
  } catch (e) {
    Swal.fire({
      title: 'Ошибка сохранения',
      text: e.message,
      icon: 'error',
    });
  }
}

async function confirmClearAll() {
  if (notes.value.length === 0) return;

  const result = await Swal.fire({
    title: 'Очистить всё?',
    text: 'Все заметки будут удалены без возможности восстановления',
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Очистить всё',
    cancelButtonText: 'Отмена',
    confirmButtonColor: '#dc3545',
  });

  if (result.isConfirmed) {
    notes.value = [];
    selectedNoteId.value = null;
  }
}

function exportNotes() {
  if (notes.value.length === 0) {
    Swal.fire({
      title: 'Нет данных для экспорта',
      text: 'Создайте хотя бы одну заметку',
      icon: 'info',
    });
    return;
  }

  const data = JSON.stringify(notes.value, null, 2);
  const blob = new Blob([data], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');

  a.href = url;
  a.download = `notes_export_${new Date().toISOString().split('T')[0]}.json`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);

  Swal.fire({
    title: 'Экспорт завершён!',
    icon: 'success',
    timer: 2000,
    showConfirmButton: false,
  });
}
</script>

<style scoped></style>
