<script>
const API_BASE = 'http://localhost:1323';

export default {
  name: 'ProductsTable',
  data() {
    return {
      items: [],
      loading: false,
      error: '',
    };
  },
  methods: {
    async load() {
      this.loading = true;
      this.error = '';
      try {
        const res = await fetch(`${API_BASE}/products/all`);
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = await res.json();
        this.items = Array.isArray(data.items) ? data.items : [];
      } catch (e) {
        this.error = 'Не удалось загрузить услуги с сервера';
        this.items = [];
      } finally {
        this.loading = false;
      }
    },
    onActionClick(title) {
      alert(`Заявка по услуге "${title}" принята!`);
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
      <h1 class="h3 mb-0">Список товаров</h1>
      <div>
        <div>
          <router-link to="/products" class="btn btn-outline-secondary"> <i class="bi-card-list"></i> Вернуться к карточкам </router-link>
        </div>
      </div>
    </div>

    <div v-if="loading" class="alert alert-info">Загрузка...</div>
    <div v-else-if="error" class="alert alert-danger">{{ error }}</div>

    <div class="card shadow rounded">
      <div class="card-body p-0">
        <div class="table-responsive">
          <table class="table table-striped align-middle mb-0">
            <thead class="table-light">
              <tr>
                <th scope="col">Изображение</th>
                <th scope="col">Название</th>
                <th scope="col" class="col-description">Модель</th>
                <th scope="col">Цена</th>
                <th scope="col" class="col-description">Действия</th>
              </tr>
            </thead>

            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>
                  <img :src="item.image" :alt="item.title" width="60" />
                </td>
                <td>{{ item.title }}</td>
                <td>{{ item.description }}</td>
                <td>{{ item.priceText }}</td>
                <td>
                  <button
                    class="btn btn-warning"
                    @click="onActionClick(item.title)"
                  >
                    <i class="bi bi-cart"></i>
                    <span class="d-none d-md-inline">{{
                      item.buttonText
                    }}</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </main>

  <footer></footer>
</template>
