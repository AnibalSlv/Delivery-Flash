const nameElement = document.getElementById("name");
const greetBtn = document.getElementById("btnGreet");
const resultElement = document.getElementById("result");

const secondaryColor = "#adb5bd";
const textColor = "#e9ecef";
const chartPalette = [
  "#000000",
  "#343a40",
  "#495057",
  "#6c757d",
  "#adb5bd",
  "#ced4da",
  "#dee2e6",
  "#e9ecef",
  "#f8f9fa",
  "#ffffff",
];

if (nameElement) {
  nameElement.focus();
}

// Escuchar el clic del botón de saludo
if (greetBtn) {
  greetBtn.addEventListener("click", async () => {
    const name = nameElement ? nameElement.value.trim() : "";
    if (name === "") return;

    try {
      // Llamada directa al backend en Go expuesto por Wails
      const result = await window.go.main.App.Greet(name);
      if (resultElement) {
        resultElement.innerText = result;
      }
    } catch (err) {
      console.error("Error al llamar a Go:", err);
    }
  });
}

const moneyFormat = new Intl.NumberFormat("es-US", {
  style: "currency",
  currency: "USD",
});

function renderChart(canvasId, config) {
  const canvas = document.getElementById(canvasId);
  if (canvas && window.Chart) {
    new Chart(canvas.getContext("2d"), config);
  }
}

async function loadDashboard() {
  try {
    const [products, topProducts, stats, users] = await Promise.all([
      window.go.services.ProductService.GetProducts(),
      window.go.services.ProductService.GetProductTop(),
      window.go.services.ProductService.GetDashboardStats(),
      window.go.services.UserService.GetUsers(),
    ]);
    const emptyMessage = document.getElementById("dashboard-products-empty");
    if (emptyMessage) emptyMessage.hidden = products.length > 0;

    const inventoryValue = document.getElementById("dashboard-inventory-value");
    const productCount = document.getElementById("dashboard-product-count");
    const customerCount = document.getElementById("dashboard-customer-count");
    if (inventoryValue) inventoryValue.textContent = moneyFormat.format(stats.InventoryValue);
    if (productCount) productCount.textContent = stats.ProductCount;
    if (customerCount) customerCount.textContent = stats.CustomerCount;
    const purchaseCount = document.getElementById("dashboard-purchase-count");
    if (purchaseCount) purchaseCount.textContent = stats.PurchaseCount;

    renderChart("miGrafica", {
      type: "bar",
      data: {
        labels: products.map((product) => product.Name),
        datasets: [
          {
            label: "Existencias",
            data: products.map((product) => product.Amount),
            backgroundColor: "rgba(193, 243, 107, 0.65)",
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { labels: { color: textColor } },
        },
        scales: {
          y: { beginAtZero: true, ticks: { color: textColor } },
          x: { ticks: { color: textColor } },
        },
      },
    });

    if (topProducts.length > 0) {
      renderChart("topProductosGrafica", {
        type: "doughnut",
        data: {
          labels: topProducts.map((product) => product.Name),
          datasets: [
            {
              label: "Precio",
              data: topProducts.map((product) => product.Price),
              backgroundColor: chartPalette,
              borderColor: secondaryColor,
              borderWidth: 2,
            },
          ],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          plugins: {
            legend: {
              position: "bottom",
              labels: { color: textColor, boxWidth: 12, font: { size: 11 } },
            },
            title: {
              display: true,
              text: "Productos por precio",
              color: textColor,
              font: { size: 14 },
            },
          },
        },
      });
    }

    const customerRows = document.getElementById("dashboard-customer-rows");
    if (customerRows) {
      customerRows.replaceChildren();
      users.slice(0, 5).forEach((user) => {
        const row = document.createElement("tr");
        [user.Name, user.Email, user.Telephone, user.Direction].forEach((value) => {
          const cell = document.createElement("td");
          cell.textContent = value;
          row.append(cell);
        });
        customerRows.append(row);
      });
      if (customerRows.childElementCount === 0) {
        const row = document.createElement("tr");
        const cell = document.createElement("td");
        cell.colSpan = 4;
        cell.textContent = "Aún no hay clientes registrados.";
        row.append(cell);
        customerRows.append(row);
      }
    }
  } catch (err) {
    const errorMessage = document.getElementById("dashboard-load-error");
    if (errorMessage) {
      errorMessage.textContent = `No se pudieron cargar los datos del dashboard: ${err}`;
      errorMessage.hidden = false;
    }
    console.error("Error al cargar el dashboard:", err);
  }
}

loadDashboard();
