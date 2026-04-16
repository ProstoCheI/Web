<template>
  <main class="container">
    

    <h1>DNC</h1>
    <p>
      Добро пожаловать! <br />
      Это персональная страница сотрудника.
    </p>

    <div class="row">
      <div class="col-md-7">
        <div class="card shadow rounded my-3">
          <div class="card-body">
            <div>
              <img
                src="/assets/img/p1.jpg"
                class="avatar"
                alt="Фото сотрудника"
              />
            </div>

            <div class="avatar-post">
              <i class="bi bi-person-circle"></i>
              Директор
            </div>

            <div class="avatar-text">Смирнов Аркадий Викторович</div>
          </div>
        </div>
      </div>

      <div class="col-md-5">
        <div class="card shadow rounded my-3 info-card">
          <div class="card-body">
            <div class="info-title"><h5>Контактная информация:</h5></div>

            <div class="info-item">
              <strong>Образование</strong>
              <div>
                «Государственный университет управления», специальность
                «Менеджмент» (2008–2012)
              </div>
            </div>

            <div class="info-item">
              <strong>Стаж работы</strong>
              <div>10 лет</div>
            </div>

            <div class="info-item">
              <strong>Телефон</strong>
              <div class="contact-phone">
                <a href="tel:+71234567890">+7 (950) 456-78-90</a>
              </div>
            </div>

            <hr />

            <div class="info-item">
              <strong>Электронная почта:</strong>
              <div class="email">
                <a href="mailto:mail1@htmlacademy.ru" class="email-text">
                  <i class="bi bi-envelope"></i>
                  mail1@htmlacademy.ru
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup></script>
