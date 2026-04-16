<template>
  <main class="container">
    <h1>DNC</h1>
    <p>
      Добро пожаловать!<br />
      Мы занимаемся подбором и продажей компьютерных комплектующих, а так же
      сборкой и обслуживанием ПК!
    </p>

    <div
      id="carouselExampleIndicators"
      class="carousel slide"
      data-bs-ride="carousel"
    >
      <div class="carousel-indicators">
        <button
          type="button"
          data-bs-target="#carouselExampleIndicators"
          data-bs-slide-to="0"
          class="active"
          aria-current="true"
          aria-label="Slide 1"
        ></button>
        <button
          type="button"
          data-bs-target="#carouselExampleIndicators"
          data-bs-slide-to="1"
          aria-label="Slide 2"
        ></button>
        <button
          type="button"
          data-bs-target="#carouselExampleIndicators"
          data-bs-slide-to="2"
          aria-label="Slide 3"
        ></button>
      </div>

      <div class="carousel-inner">
        <div class="carousel-item active">
          <img src="/assets/img/MB.png" class="d-block w-100" alt="MB" />
        </div>
        <div class="carousel-item">
          <img src="/assets/img/GPU.png" class="d-block w-100" alt="GPU" />
        </div>
        <div class="carousel-item">
          <img src="/assets/img/RAM.png" class="d-block w-100" alt="RAM" />
        </div>
      </div>

      <button
        class="carousel-control-prev"
        type="button"
        data-bs-target="#carouselExampleIndicators"
        data-bs-slide="prev"
      >
        <span class="carousel-control-prev-icon" aria-hidden="true"></span>
        <span class="visually-hidden">Previous</span>
      </button>

      <button
        class="carousel-control-next"
        type="button"
        data-bs-target="#carouselExampleIndicators"
        data-bs-slide="next"
      >
        <span class="carousel-control-next-icon" aria-hidden="true"></span>
        <span class="visually-hidden">Next</span>
      </button>
    </div>

    <section class="reviews-section">
      <h2 class="reviews-title">Отзывы наших клиентов</h2>

      <div id="reviews-container">
        <div class="review-card">
          <div class="review-header">
            <span class="review-author">Иван Петров</span>
            <span class="review-date">15.12.2023</span>
          </div>
          <div class="review-rating">★★★★★</div>
          <p class="review-text">
            Собрал себе компьютер в этом магазине, всё летает. Спасибо огромное!
          </p>
        </div>

        <div class="review-card">
          <div class="review-header">
            <span class="review-author">Аркадий Сидоров</span>
            <span class="review-date">10.09.2024</span>
          </div>
          <div class="review-rating">★★★★☆</div>
          <p class="review-text">
            Заказал материнскую плату. Небольшие замечания по упаковке, но в
            целом все отлично.
          </p>
        </div>

        <div class="review-card">
          <div class="review-header">
            <span class="review-author">Алексей Козлов</span>
            <span class="review-date">05.04.2022</span>
          </div>
          <div class="review-rating">★★★★★</div>
          <p class="review-text">
            Купил видеокарту, работает отлично, не греется и не шумит.
          </p>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup></script>
