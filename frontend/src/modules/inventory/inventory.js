const rows = document.getElementById("inventory-product-rows");
const search = document.querySelector(".inventory-search input");
const stockFilter = document.getElementById("inventory-stock-filter");
const productDialog = document.getElementById("inventory-product-dialog");
const productForm = document.getElementById("inventory-product-form");
const formError = document.getElementById("inventory-form-error");
const loadError = document.getElementById("inventory-load-error");
const moneyFormat = new Intl.NumberFormat("es-US", {
    style: "currency",
    currency: "USD",
});

let products = [];

function getStockStatus(amount) {
    if (amount === 0) return "empty";
    if (amount <= 5) return "low";
    return "available";
}

function updateSummary() {
    document.getElementById("inventory-product-count").textContent = products.length;
    document.getElementById("inventory-stock-total").textContent =
        products.reduce((sum, product) => sum + product.Amount, 0);
    document.getElementById("inventory-low-stock").textContent =
        products.filter((product) => getStockStatus(product.Amount) === "low").length;
    document.getElementById("inventory-out-of-stock").textContent =
        products.filter((product) => getStockStatus(product.Amount) === "empty").length;
    document.getElementById("inventory-product-count-label").textContent =
        `${products.length} ${products.length === 1 ? "producto" : "productos"}`;
}

function renderProducts() {
    const query = search.value.trim().toLocaleLowerCase();
    const statusFilter = stockFilter.value;
    rows.replaceChildren();

    products
        .filter((product) => {
            const matchesName = product.Name.toLocaleLowerCase().includes(query);
            const matchesStatus = statusFilter === "all" ||
                getStockStatus(product.Amount) === statusFilter;
            return matchesName && matchesStatus;
        })
        .forEach((product) => {
            const status = getStockStatus(product.Amount);
            const row = document.createElement("tr");

            const productCell = document.createElement("td");
            const productInfo = document.createElement("span");
            productInfo.className = "inventory-product";
            const icon = document.createElement("span");
            icon.className = "inventory-product-icon";
            icon.setAttribute("aria-hidden", "true");
            icon.textContent = "🛒";
            const name = document.createElement("span");
            name.textContent = product.Name;
            productInfo.append(icon, name);
            productCell.append(productInfo);

            const idCell = document.createElement("td");
            idCell.textContent = product.ID;

            const priceCell = document.createElement("td");
            const price = document.createElement("strong");
            price.textContent = moneyFormat.format(product.Total);
            priceCell.append(price);

            const amountCell = document.createElement("td");
            const amount = document.createElement("span");
            amount.className = "inventory-quantity";
            amount.textContent = `${product.Amount} unidades`;
            const track = document.createElement("span");
            track.className = `inventory-stock-track${status === "empty" ? " empty" : status === "low" ? " low" : ""}`;
            const bar = document.createElement("span");
            bar.style.width = `${Math.min(product.Amount, 50) * 2}%`;
            track.append(bar);
            amountCell.append(amount, track);

            const statusCell = document.createElement("td");
            const badge = document.createElement("span");
            badge.className = `inventory-status inventory-${status}`;
            badge.textContent = status === "empty" ? "Agotado" : status === "low" ? "Stock bajo" : "En stock";
            statusCell.append(badge);

            row.append(productCell, idCell, priceCell, amountCell, statusCell);
            rows.append(row);
        });

    if (rows.childElementCount === 0) {
        const row = document.createElement("tr");
        const cell = document.createElement("td");
        cell.colSpan = 5;
        cell.textContent = products.length === 0
            ? "Aún no hay productos en el inventario."
            : "No hay productos que coincidan con el filtro.";
        row.append(cell);
        rows.append(row);
    }

    updateSummary();
}

async function loadProducts() {
    loadError.hidden = true;
    try {
        products = await window.go.services.ProductService.GetProducts();
        renderProducts();
    } catch (error) {
        loadError.textContent = `No se pudieron cargar los productos: ${error}`;
        loadError.hidden = false;
    }
}

document.getElementById("inventory-add-button").addEventListener("click", () => {
    formError.hidden = true;
    productForm.reset();
    productDialog.showModal();
});

document.getElementById("inventory-cancel-button").addEventListener("click", () => {
    productDialog.close();
});

productForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    formError.hidden = true;

    const formData = new FormData(productForm);
    try {
        await window.go.services.ProductService.CreateProduct(
            formData.get("name"),
            Number(formData.get("amount")),
            Number(formData.get("total")),
        );
        productDialog.close();
        await loadProducts();
    } catch (error) {
        formError.textContent = `No se pudo guardar el producto: ${error}`;
        formError.hidden = false;
    }
});

search.addEventListener("input", renderProducts);
stockFilter.addEventListener("change", renderProducts);
loadProducts();
