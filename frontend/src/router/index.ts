import { createRouter, createWebHistory } from "vue-router";
import LoginView from "../views/login-view.vue";
import DashboardView from "../views/dashboard/dashboard-view.vue";
import SizeView from "../views/master/size/size-view.vue";
import MaterialView from "../views/master/material/material-view.vue";
import StyleView from "../views/master/style/style-view.vue";
import ObjectView from "../views/master/object/object-view.vue";
import ClientView from "../views/transaction/client/client-view.vue";
import CommissionListView from "../views/transaction/commission/commission-list-view.vue";
import WorkBoardView from "../views/transaction/board/work-board-view.vue";
import UserView from "../views/setting/user-view.vue";
import PainterView from "../views/painter/painter-view.vue";
import PainterStockView from "../views/painter/painter-stock-view.vue";
import PainterRequestView from "../views/painter/painter-request-view.vue";
import CommissionView from "../views/transaction/commission/commission-view.vue";
import HistoryTransactionView from "../views/history-transaction/history-transaction-view.vue";
import CashInView from "../views/cashflow/cashin/cashin-view.vue";
import CashoutView from "../views/cashflow/cashout/cashout-view.vue";
import FinancialReportView from "../views/cashflow/financial-report/financial-report-view.vue";
import MaterialComponent from "../views/master/materialComponent/materialComponent.vue";
import ProductView from "../views/master/product/product-view.vue";
import PurchaseOrderView from "../views/purchasing/purchase-order/purchase-order.vue";
import ReceiveGoodsView from "../views/purchasing/receive-goods/receive-goods-view.vue";
import CurrentStockView from "../views/inventory/current-stock/current-stock-view.vue";
import CommissionDocumentView from "../views/transaction/document/commission-document-view.vue";
import OrderTrackingView from "../views/public/order-tracking-view.vue";
import PurchaseOrderFormView from "../views/purchasing/purchase-order/purchase-order-form.vue";

const routes = [
  // Situs untuk pengunjung, dibuka tanpa login.
  {
    path: "/",
    name: "Landing",
    component: () => import("../views/public/landing-view.vue"),
  },
  {
    path: "/collections/:id?",
    name: "Collections",
    component: () => import("../views/public/collections-view.vue"),
  },
  {
    path: "/order",
    name: "Order",
    component: () => import("../views/public/order-view.vue"),
  },
  {
    path: "/website",
    name: "SiteEditor",
    component: () => import("../views/website/site-editor-view.vue"),
    meta: { requiresAuth: true },
  },
  {
    path: "/website/preview",
    name: "SitePreview",
    component: () => import("../views/website/site-preview-view.vue"),
    meta: { requiresAuth: true },
  },
  {
    // Dibuka client tanpa login.
    path: "/pantau/:token",
    name: "OrderTracking",
    component: OrderTrackingView,
  },
  {
    path: "/login",
    name: "Login",
    component: LoginView,
  },
  {
    path: "/dashboard",
    name: "Dashboard",
    component: DashboardView,
    meta: { requiresAuth: true },
  },
  {
    path: "/setting/users",
    name: "Users",
    component: UserView,
    meta: { requiresAuth: true },
  },
  {
    path: "/pelukis",
    name: "Painter",
    component: PainterView,
    meta: { requiresAuth: true, painter: true },
  },
  {
    path: "/pelukis/gudang",
    name: "PainterStock",
    component: PainterStockView,
    meta: { requiresAuth: true, painter: true },
  },
  {
    path: "/pelukis/permintaan",
    name: "PainterRequest",
    component: PainterRequestView,
    meta: { requiresAuth: true, painter: true },
  },
  {
    path: "/master/size",
    name: "Size",
    component: SizeView,
    meta: { requiresAuth: true },
  },
  {
    path: "/master/material",
    name: "Material",
    component: MaterialView,
    meta: { requiresAuth: true },
  },
  {
    path: "/master/styles",
    name: "Style",
    component: StyleView,
    meta: { requiresAuth: true },
  },
  {
    path: "/master/product",
    name: "Product",
    component: ProductView,
    meta: { requiresAuth: true },
  },
  {
    path: "/master/saints",
    name: "Saints",
    component: ObjectView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/clients",
    name: "Client",
    component: ClientView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/commissions",
    name: "CommissionList",
    component: CommissionListView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/requests",
    name: "OrderRequests",
    component: () =>
      import("../views/transaction/request/order-request-view.vue"),
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/board",
    name: "WorkBoard",
    component: WorkBoardView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/commissions/create",
    name: "CreateCommission",
    component: CommissionView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/commissions/:id(\\d+)/edit",
    name: "EditCommission",
    component: CommissionView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/commissions/:id(\\d+)/invoice",
    name: "CommissionInvoice",
    component: CommissionDocumentView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/commissions/:id(\\d+)/receipt/:paymentId(\\d+)",
    name: "CommissionReceipt",
    component: CommissionDocumentView,
    meta: { requiresAuth: true },
  },
  {
    path: "/purchasing/receive-goods",
    name: "ReceiveGoods",
    component: ReceiveGoodsView,
    meta: { requiresAuth: true },
  },
  {
    path: "/inventory/current-stock",
    name: "CurrentStock",
    component: CurrentStockView,
    meta: { requiresAuth: true },
  },
  {
    path: "/transaction/history-transaction",
    name: "HistoryTransaction",
    component: HistoryTransactionView,
    meta: { requiresAuth: true },
  },
  {
    path: "/cashflow/cash-in",
    name: "CashIn",
    component: CashInView,
    meta: { requiresAuth: true },
  },
  {
    path: "/cashflow/cash-out",
    name: "CashOut",
    component: CashoutView,
    meta: { requiresAuth: true },
  },
  {
    path: "/cashflow/withdrawals/:id(\\d+)/document",
    name: "WithdrawalDocument",
    component: () =>
      import("../views/cashflow/cashout/withdrawal-document-view.vue"),
    meta: { requiresAuth: true },
  },
  {
    path: "/cashflow/report",
    name: "FinancialReport",
    component: FinancialReportView,
    meta: { requiresAuth: true },
  },
  {
    path: "/master/material-components",
    name: "MaterialComponent",
    component: MaterialComponent,
    meta: { requiresAuth: true },
  },
  {
    path: "/purchasing/purchase-order",
    name: "PurchaseOrder",
    component: PurchaseOrderView,
    meta: { requiresAuth: true },
  },
  {
    path: "/purchasing/purchase-order/form",
    name: "PurchaseOrderForm",
    component: PurchaseOrderFormView,
    meta: { requiresAuth: true },
  },
  {
    path: "/purchasing/purchase-order/form/:id",
    name: "PurchaseOrderFormEdit",
    component: PurchaseOrderFormView,
    meta: {
      requiresAuth: true,
    },
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  // Selain link ke bagian halaman, posisi gulir dibiarkan seperti sebelumnya.
  scrollBehavior: (to) => {
    const el = to.hash && document.getElementById(to.hash.slice(1));
    // 112: tinggi header situs yang menempel di atas.
    return el ? { el, top: 112, behavior: "smooth" } : undefined;
  },
});

router.beforeEach((to, _from) => {
  const token = localStorage.getItem("token");

  if (to.meta.requiresAuth && !token) {
    return "/login";
  } else if (to.name === "Login" && token) {
    return "/dashboard";
  }

  // Hanya mengatur tampilan; aksesnya sendiri dijaga oleh backend.
  const isPainter = localStorage.getItem("role") === "painter";
  if (to.meta.requiresAuth && isPainter !== !!to.meta.painter) {
    return isPainter ? "/pelukis" : "/dashboard";
  }
});

export default router;
