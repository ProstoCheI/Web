import { createRouter, createWebHistory } from "vue-router";

import Home from "../views/Home.vue";
import About from "../views/About.vue";
import Products from "../views/Products.vue";
import ProductsTable from "../views/ProductsTable.vue";
import Box1 from "../views/Box1.vue";
import Box2 from "../views/Box2.vue";
import Box3 from "../views/Box3.vue";

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/", name: "home", component: Home },
    { path: "/about", name: "about", component: About },
    { path: "/products", name: "products", component: Products },
    {
      path: "/products-table",
      name: "products-table",
      component: ProductsTable,
    },
    { path: "/box1", name: "box1", component: Box1 },
    { path: "/box2", name: "box2", component: Box2 },
    { path: "/box3", name: "box3", component: Box3 },
  ],
});

export default router;
