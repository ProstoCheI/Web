<template>
  <main class="container">
    <h1>Сотрудники</h1>
    <p>У нас очень дружный коллектив!</p>

    <div class="row">
      <div class="col-md-4">
        <div class="card shadow rounded my-3 position-relative">
          <div class="card-body">
            <div>
              <img src="/assets/img/p1.jpg" class="avatar" alt="Сотрудник 1" />
            </div>

            <div class="avatar-post">
              <i class="bi bi-person-circle"></i>
              Директор
            </div>

            <div class="avatar-text">Смирнов Аркадий Викторович</div>

            <div class="email">
              <a href="mailto:mail1@htmlacademy.ru" class="email-text">
                <i class="bi bi-envelope"></i> Моя почта
              </a>
            </div>

            <router-link
              to="/box1"
              class="stretched-link"
              aria-label="Открыть карточку директора"
            />
          </div>
        </div>
      </div>

      <div class="col-md-4">
        <div class="card shadow rounded my-3 position-relative">
          <div class="card-body">
            <div>
              <img src="/assets/img/p2.jpg" class="avatar" alt="Сотрудник 2" />
            </div>

            <div class="avatar-post">
              <i class="bi bi-person-circle"></i> Продавец-консультант
            </div>

            <div class="avatar-text">Петров Максим Сергеевич</div>

            <div class="email">
              <a href="mailto:mail2@htmlacademy.ru" class="email-text">
                <i class="bi bi-envelope"></i> Моя почта
              </a>
            </div>

            <router-link
              to="/box2"
              class="stretched-link"
              aria-label="Открыть карточку продавца-консультанта"
            />
          </div>
        </div>
      </div>

      <div class="col-md-4">
        <div class="card shadow rounded my-3 position-relative">
          <div class="card-body">
            <div>
              <img src="/assets/img/p3.jpg" class="avatar" alt="Сотрудник 3" />
            </div>

            <div class="avatar-post">
              <i class="bi bi-person-circle"></i> Сборщик ПК
            </div>

            <div class="avatar-text">Волков Денис Игоревич</div>

            <div class="email">
              <a href="mailto:mail3@htmlacademy.ru" class="email-text">
                <i class="bi bi-envelope"></i> Моя почта
              </a>
            </div>

            <router-link
              to="/box3"
              class="stretched-link"
              aria-label="Открыть карточку сборщика ПК"
            />
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup></script>
