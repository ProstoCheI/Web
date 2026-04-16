<template>
  <header>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
      <div class="container-fluid">
        <router-link class="navbar-brand" to="/">
          <img src="/assets/img/logo.png" alt="Лого" width="24" height="24" />
          Мой сайт
        </router-link>

        <button
          class="navbar-toggler"
          type="button"
          data-bs-toggle="collapse"
          data-bs-target="#navbarNav"
          aria-controls="navbarNav"
          aria-expanded="false"
          aria-label="Toggle navigation"
        >
          <span class="navbar-toggler-icon"></span>
        </button>

        <div class="collapse navbar-collapse" id="navbarNav">
          <ul class="navbar-nav">
            <li class="nav-item">
              <router-link class="nav-link" to="/" exact-active-class="active">
                <i class="bi bi-house"></i> Главная
              </router-link>
            </li>

            <li class="nav-item">
              <router-link
                class="nav-link"
                to="/products"
                active-class="active"
              >
                <i class="bi bi-bag"></i> Товары
              </router-link>
            </li>

            <li class="nav-item">
              <router-link class="nav-link" to="/about" active-class="active">
                <i class="bi bi-info-square"></i> О нас
              </router-link>
            </li>
          </ul>
        </div>
      </div>
    </nav>
  </header>
</template>
