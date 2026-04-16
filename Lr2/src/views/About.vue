<template>
  <div class="card">
    <div class="card-body">
      <h3>Об авторе</h3>
      <div class="row">
        <div class="col-12 col-md-4 text-center">
          <img :src="photoUrl" alt="Фото" class="img-fluid rounded mb-2" style="max-width:200px" />
        </div>
        <div class="col-12 col-md-8">
          <p><strong>ФИО:</strong> Шишкин Матвей Максимович</p>
          <p><strong>Группа:</strong> ПИНб-31</p>
          <p><strong>Коротко о себе:</strong> Студент</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
    import photoUrl from '@/assets/photo.jpg'
</script>

<style scoped>
</style>
