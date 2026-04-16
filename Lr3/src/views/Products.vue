<script>
const API_BASE = 'http://localhost:1323';

export default {
  name: 'Products',
  data() {
    return {
      items: [],
      page: 1,
      limit: 3,
      total: 0,
      loading: false,
      error: '',
    };
  },
  computed: {
    totalPages() {
      const pages = Math.ceil(this.total / this.limit);
      return pages <= 0 ? 1 : pages;
    },
    pagesList() {
      return Array.from({ length: this.totalPages }, (_, i) => i + 1);
    },
    canPrev() {
      return this.page > 1 && !this.loading;
    },
    canNext() {
      return this.page < this.totalPages && !this.loading;
    },
  },
  methods: {
    async load() {
      this.loading = true;
      this.error = '';

      try {
        const url = `${API_BASE}/products?page=${this.page}&limit=${this.limit}`;
        const res = await fetch(url);

        if (!res.ok) {
          throw new Error(`HTTP ${res.status}`);
        }

        const data = await res.json();

        this.items = Array.isArray(data.items) ? data.items : [];
        this.total = typeof data.total === 'number' ? data.total : 0;

        if (this.page > this.totalPages) {
          this.page = this.totalPages;
          return await this.load();
        }
      } catch (e) {
        this.error =
          'Не удалось загрузить услуги с сервера (проверь, что go-сервер запущен на 1323)';
        this.items = [];
        this.total = 0;
      } finally {
        this.loading = false;
      }
    },

    goToPage(p) {
      if (this.loading) return;
      if (p < 1 || p > this.totalPages) return;
      if (p === this.page) return;

      this.page = p;
      this.load();
    },

    prev() {
      if (!this.canPrev) return;
      this.goToPage(this.page - 1);
    },

    next() {
      if (!this.canNext) return;
      this.goToPage(this.page + 1);
    },

    onActionClick(title) {
      alert(`Товар "${title}" добавлен в корзину!`);
    },
  },
  mounted() {
    this.load();
  },
};
</script>

<template>
  <main class="container my-5">
    <div class="d-flex justify-content-between align-items-center mb-3">
      <h1>Товары</h1>
      <div>
        <div>
          <router-link to="/products-table" class="btn btn-outline-secondary"> <i class="bi-card-list"></i> Перейти к таблице </router-link>
        </div>
      </div>
    </div>

    <nav class="mb-3" aria-label="Pagination">
      <ul class="pagination pagination-sm justify-content-start">
        <li class="page-item" :class="{ disabled: !canPrev }">
          <button class="page-link" @click="prev">Предыдущая</button>
        </li>

        <li
          class="page-item"
          v-for="p in pagesList"
          :key="p"
          :class="{ active: p === page, disabled: loading }"
        >
          <button class="page-link" @click="goToPage(p)">{{ p }}</button>
        </li>

        <li class="page-item" :class="{ disabled: !canNext }">
          <button class="page-link" @click="next">Следующая</button>
        </li>
      </ul>
    </nav>

    <div v-if="loading" class="alert alert-info">Загрузка...</div>
    <div v-else-if="error" class="alert alert-danger">{{ error }}</div>

    <div v-else>
      <div v-if="items.length === 0" class="alert alert-warning">
        На сервере нет товаров для отображения.
      </div>

      <div
        v-else
        class="card shadow rounded my-3"
        v-for="item in items"
        :key="item.id"
      >
        <div class="card-body">
          <div class="row">
            <div class="col-md-2">
              <img :src="item.image" class="product-image" :alt="item.title" />
            </div>

            <div class="col-md-10 d-flex flex-column">
              <div class="product-name">{{ item.title }}</div>
              <div class="product-description">{{ item.description }}</div>

              <div class="flex-grow-1"></div>

              <div class="d-flex justify-content-end align-items-center">
                <div class="product-price me-3">{{ item.priceText }}</div>

                <button
                  class="btn btn-warning"
                  :title="item.buttonText"
                  @click="onActionClick(item.title)"
                >
                  <i class="bi bi-cart"></i>
                  <span class="d-none d-md-inline">{{ item.buttonText }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </main>

  <footer></footer>
</template>
