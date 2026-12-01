const cart = new Map();
const cartPanel = document.getElementById("cart-panel");
const cartBackdrop = document.getElementById("cart-backdrop");
const openCartButton = document.getElementById("open-cart");
const cartView = document.getElementById("cart-view");
const checkoutView = document.getElementById("checkout-view");
const checkoutButton = document.getElementById("checkout-button");
const backToCartButton = document.getElementById("back-to-cart");
const checkoutForm = document.getElementById("checkout-form");
const checkoutTotal = document.getElementById("checkout-total");
const checkoutMessage = document.getElementById("checkout-message");
const cartItems = document.getElementById("cart-items");
const cartCount = document.getElementById("cart-count");
const cartTitleCount = document.getElementById("cart-title-count");
const cartSubtotal = document.getElementById("cart-subtotal");
const closeCartButton = document.getElementById("close-cart");
const searchInput = document.getElementById("product-search");
const productGrid = document.getElementById("store-product-grid");
const noProductsMessage = document.getElementById("no-products");
const productLoadError = document.getElementById("product-load-error");

const moneyFormat = new Intl.NumberFormat("es-US", {
    style: "currency",
    currency: "USD",
});

function openCart() {
    showCartView();
    cartPanel.hidden = false;
    cartBackdrop.hidden = false;
    openCartButton.setAttribute("aria-expanded", "true");
    closeCartButton.focus();
}

function closeCart() {
    cartPanel.hidden = true;
    cartBackdrop.hidden = true;
    openCartButton.setAttribute("aria-expanded", "false");
    openCartButton.focus();
}

function showCartView() {
    cartView.hidden = false;
    checkoutView.hidden = true;
    checkoutMessage.hidden = true;
}

function showCheckoutView() {
    cartView.hidden = true;
    checkoutView.hidden = false;
    checkoutTotal.textContent = cartSubtotal.textContent;
    checkoutForm.elements.namedItem("name").focus();
}

function renderCart() {
    const products = Array.from(cart.values());
    const itemCount = products.reduce((total, product) => total + product.quantity, 0);
    const subtotal = products.reduce((total, product) => total + product.price * product.quantity, 0);

    cartCount.textContent = itemCount;
    cartTitleCount.textContent = `(${itemCount})`;
    cartSubtotal.textContent = moneyFormat.format(subtotal);
    checkoutTotal.textContent = cartSubtotal.textContent;
    checkoutButton.disabled = itemCount === 0;
    cartItems.replaceChildren();

    if (products.length === 0) {
        const emptyMessage = document.createElement("p");
        emptyMessage.className = "cart-empty";
        emptyMessage.textContent = "Tu carrito está vacío. Agrega algo para empezar.";
        cartItems.append(emptyMessage);
        return;
    }

    products.forEach((product) => {
        const item = document.createElement("article");
        item.className = "cart-item";

        const icon = document.createElement("span");
        icon.className = "cart-item-icon";
        icon.setAttribute("aria-hidden", "true");
        icon.textContent = "🛒";

        const details = document.createElement("div");
        details.className = "cart-item-details";

        const name = document.createElement("strong");
        name.textContent = product.name;

        const stock = document.createElement("span");
        stock.textContent = `${product.amount} unidades disponibles`;

        const price = document.createElement("b");
        price.textContent = moneyFormat.format(product.price * product.quantity);

        const controls = document.createElement("div");
        controls.className = "cart-item-controls";

        const decrease = document.createElement("button");
        decrease.type = "button";
        decrease.textContent = "−";
        decrease.setAttribute("aria-label", `Quitar una unidad de ${product.name}`);
        decrease.addEventListener("click", () => changeQuantity(product.id, -1));

        const quantity = document.createElement("span");
        quantity.textContent = product.quantity;

        const increase = document.createElement("button");
        increase.type = "button";
        increase.textContent = "+";
        increase.disabled = product.quantity >= product.amount;
        increase.setAttribute("aria-label", `Agregar una unidad de ${product.name}`);
        increase.addEventListener("click", () => changeQuantity(product.id, 1));

        const remove = document.createElement("button");
        remove.className = "cart-item-remove";
        remove.type = "button";
        remove.textContent = "Quitar";
        remove.addEventListener("click", () => {
            cart.delete(product.id);
            renderCart();
        });

        controls.append(decrease, quantity, increase);
        details.append(name, stock, price, controls);
        item.append(icon, details, remove);
        cartItems.append(item);
    });
}

function changeQuantity(id, amount) {
    const product = cart.get(id);
    if (!product) return;

    product.quantity = Math.min(product.amount, product.quantity + amount);
    if (product.quantity <= 0) {
        cart.delete(id);
    }
    renderCart();
}

function filterProducts() {
    const query = searchInput.value.trim().toLocaleLowerCase();
    let visibleProducts = 0;

    productGrid.querySelectorAll(".store-product-card").forEach((card) => {
        const matches = card.dataset.name.toLocaleLowerCase().includes(query);
        card.hidden = !matches;
        if (matches) visibleProducts += 1;
    });

    noProductsMessage.textContent = query
        ? "No encontramos productos con ese nombre."
        : "Aún no hay productos en el catálogo.";
    noProductsMessage.hidden = visibleProducts > 0;
}

function renderProducts(products) {
    productGrid.querySelectorAll(".store-product-card").forEach((card) => card.remove());

    products.forEach((product) => {
        const card = document.createElement("article");
        card.className = "store-product-card";
        card.dataset.id = product.ID;
        card.dataset.name = product.Name;

        const art = document.createElement("div");
        art.className = "store-product-art art-fruit";
        const icon = document.createElement("span");
        icon.setAttribute("aria-hidden", "true");
        icon.textContent = "🛒";
        art.append(icon);

        const info = document.createElement("div");
        info.className = "store-product-info";
        const name = document.createElement("h3");
        name.textContent = product.Name;
        const stock = document.createElement("p");
        stock.textContent = `${product.Amount} unidades disponibles`;

        const buyRow = document.createElement("div");
        buyRow.className = "product-buy-row";
        const price = document.createElement("strong");
        price.textContent = moneyFormat.format(product.Total);
        const addButton = document.createElement("button");
        addButton.className = "add-to-cart";
        addButton.type = "button";
        addButton.disabled = product.Amount === 0;
        addButton.textContent = product.Amount === 0 ? "Agotado" : "Agregar +";
        addButton.addEventListener("click", () => {
            const item = cart.get(product.ID);
            if (item) {
                item.quantity = Math.min(item.amount, item.quantity + 1);
            } else if (product.Amount > 0) {
                cart.set(product.ID, {
                    id: product.ID,
                    name: product.Name,
                    price: product.Total,
                    amount: product.Amount,
                    quantity: 1,
                });
            }
            renderCart();
            openCart();
        });

        buyRow.append(price, addButton);
        info.append(name, stock, buyRow);
        card.append(art, info);
        productGrid.insertBefore(card, noProductsMessage);
    });

    filterProducts();
}

openCartButton.addEventListener("click", openCart);
closeCartButton.addEventListener("click", closeCart);
cartBackdrop.addEventListener("click", closeCart);
checkoutButton.addEventListener("click", showCheckoutView);
backToCartButton.addEventListener("click", () => {
    showCartView();
    checkoutButton.focus();
});

checkoutForm.addEventListener("input", () => {
    checkoutMessage.hidden = true;
});

checkoutForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    checkoutMessage.hidden = true;

    const formData = new FormData(checkoutForm);
    try {
        const items = Array.from(cart.values(), (product) => ({
            ProductID: product.id,
            Quantity: product.quantity,
        }));
        await window.go.services.PurchaseService.CreatePurchase(
            formData.get("name"),
            formData.get("email"),
            formData.get("phone"),
            formData.get("address"),
            items,
        );
        cart.clear();
        renderCart();
        checkoutForm.reset();
        await loadProducts();
        checkoutMessage.textContent = "Compra registrada correctamente.";
        checkoutMessage.hidden = false;
    } catch (error) {
        checkoutMessage.textContent = `No se pudieron guardar tus datos: ${error}`;
        checkoutMessage.hidden = false;
    }
});

document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !cartPanel.hidden) {
        closeCart();
    }
});

searchInput.addEventListener("input", filterProducts);

async function loadProducts() {
    try {
        const products = await window.go.services.ProductService.GetProducts();
        renderProducts(products);
        productLoadError.hidden = true;
    } catch (error) {
        productLoadError.textContent = `No se pudieron cargar los productos: ${error}`;
        productLoadError.hidden = false;
    }
}

renderCart();
loadProducts();
