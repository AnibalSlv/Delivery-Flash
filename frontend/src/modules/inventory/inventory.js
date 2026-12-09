const rows = document.getElementById("inventory-product-rows");
const search = document.querySelector(".inventory-search input");
const stockFilter = document.getElementById("inventory-stock-filter");
const categoryFilter = document.getElementById("inventory-category-filter");
const productDialog = document.getElementById("inventory-product-dialog");
const productForm = document.getElementById("inventory-product-form");
const formError = document.getElementById("inventory-form-error");
const loadError = document.getElementById("inventory-load-error");
const dialogTitle = document.getElementById("inventory-dialog-title");
const saveButton = document.getElementById("inventory-save-button");
const moneyFormat = new Intl.NumberFormat("es-US", {
    style: "currency",
    currency: "USD",
});

let products = [];
let editingProductID = null;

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
    const selectedCategory = categoryFilter.value;
    const categories = [...new Set(products.map((product) => product.Category).filter(Boolean))]
        .sort((left, right) => left.localeCompare(right));
    categoryFilter.replaceChildren(new Option("Todas las categorías", "all"));
    categories.forEach((category) => categoryFilter.add(new Option(category, category)));
    categoryFilter.value = categories.includes(selectedCategory) ? selectedCategory : "all";

    rows.replaceChildren();

    products
        .filter((product) => {
            const matchesQuery = [product.ID, product.Name, product.Category]
                .some((value) => String(value).toLocaleLowerCase().includes(query));
            const matchesStatus = statusFilter === "all" ||
                getStockStatus(product.Amount) === statusFilter;
            const matchesCategory = categoryFilter.value === "all" ||
                product.Category === categoryFilter.value;
            return matchesQuery && matchesStatus && matchesCategory;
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

            const categoryCell = document.createElement("td");
            categoryCell.textContent = product.Category || "Sin categoría";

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

            const actionsCell = document.createElement("td");
            const editButton = document.createElement("button");
            editButton.className = "inventory-action";
            editButton.type = "button";
            editButton.textContent = "✎";
            editButton.title = `Editar ${product.Name}`;
            editButton.setAttribute("aria-label", `Editar ${product.Name}`);
            editButton.addEventListener("click", () => openEditDialog(product));
            const deleteButton = document.createElement("button");
            deleteButton.className = "inventory-action inventory-delete-action";
            deleteButton.type = "button";
            deleteButton.textContent = "×";
            deleteButton.title = `Eliminar ${product.Name}`;
            deleteButton.setAttribute("aria-label", `Eliminar ${product.Name}`);
            deleteButton.addEventListener("click", () => deleteProduct(product));
            actionsCell.append(editButton, deleteButton);

            row.append(productCell, idCell, categoryCell, priceCell, amountCell, statusCell, actionsCell);
            rows.append(row);
        });

    if (rows.childElementCount === 0) {
        const row = document.createElement("tr");
        const cell = document.createElement("td");
        cell.colSpan = 7;
        cell.textContent = products.length === 0
            ? "Aún no hay productos en el inventario."
            : "No hay productos que coincidan con el filtro.";
        row.append(cell);
        rows.append(row);
    }

    updateSummary();
}

function openEditDialog(product) {
    editingProductID = product.ID;
    productForm.reset();
    productForm.elements.name.value = product.Name;
    productForm.elements.category.value = product.Category;
    productForm.elements.amount.value = product.Amount;
    productForm.elements.total.value = product.Total;
    dialogTitle.textContent = "Editar producto";
    saveButton.textContent = "Guardar cambios";
    formError.hidden = true;
    productDialog.showModal();
}

async function deleteProduct(product) {
    if (!window.confirm(`¿Eliminar "${product.Name}" del inventario?`)) return;

    loadError.hidden = true;
    try {
        await window.go.services.ProductService.DeleteProduct(product.ID);
        await loadProducts();
    } catch (error) {
        loadError.textContent = `No se pudo eliminar el producto: ${error}`;
        loadError.hidden = false;
    }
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
    editingProductID = null;
    formError.hidden = true;
    productForm.reset();
    dialogTitle.textContent = "Agregar producto a la tienda";
    saveButton.textContent = "Guardar producto";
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
        if (editingProductID === null) {
            await window.go.services.ProductService.CreateProduct(
                formData.get("name"),
                formData.get("category"),
                Number(formData.get("amount")),
                Number(formData.get("total")),
            );
        } else {
            await window.go.services.ProductService.UpdateProduct(
                editingProductID,
                formData.get("name"),
                formData.get("category"),
                Number(formData.get("amount")),
                Number(formData.get("total")),
            );
        }
        productDialog.close();
        editingProductID = null;
        await loadProducts();
    } catch (error) {
        formError.textContent = `No se pudo guardar el producto: ${error}`;
        formError.hidden = false;
    }
});

search.addEventListener("input", renderProducts);
stockFilter.addEventListener("change", renderProducts);
categoryFilter.addEventListener("change", renderProducts);
loadProducts();
