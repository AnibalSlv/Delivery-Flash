const ordersRows = document.getElementById("orders-rows");
const ordersLoadError = document.getElementById("orders-load-error");
const moneyFormat = new Intl.NumberFormat("es-US", {
    style: "currency",
    currency: "USD",
});
const states = ["Pendiente", "Preparando", "En camino", "Entregado", "Cancelado"];

function updateSummary(purchases) {
    document.getElementById("orders-total").textContent = purchases.length;
    document.getElementById("orders-pending").textContent =
        purchases.filter((purchase) => purchase.State === "Pendiente").length;
    document.getElementById("orders-shipping").textContent =
        purchases.filter((purchase) => purchase.State === "En camino").length;
    document.getElementById("orders-delivered").textContent =
        purchases.filter((purchase) => purchase.State === "Entregado").length;
}

function renderPurchases(purchases) {
    ordersRows.replaceChildren();

    if (purchases.length === 0) {
        const row = document.createElement("tr");
        const cell = document.createElement("td");
        cell.colSpan = 5;
        cell.textContent = "Aún no hay compras registradas.";
        row.append(cell);
        ordersRows.append(row);
        updateSummary(purchases);
        return;
    }

    purchases.forEach((purchase) => {
        const row = document.createElement("tr");
        [purchase.UserName, purchase.Email, purchase.ProductName].forEach((value) => {
            const cell = document.createElement("td");
            cell.textContent = value;
            row.append(cell);
        });

        const stateCell = document.createElement("td");
        const stateSelect = document.createElement("select");
        stateSelect.className = "purchase-state";
        states.forEach((state) => {
            const option = document.createElement("option");
            option.value = state;
            option.textContent = state;
            option.selected = state === purchase.State;
            stateSelect.append(option);
        });
        stateSelect.addEventListener("change", async () => {
            stateSelect.disabled = true;
            try {
                await window.go.services.PurchaseService.UpdatePurchaseState(
                    purchase.ProductID,
                    purchase.UserID,
                    stateSelect.value,
                );
                purchase.State = stateSelect.value;
                updateSummary(purchases);
                ordersLoadError.hidden = true;
            } catch (error) {
                stateSelect.value = purchase.State;
                ordersLoadError.textContent = `No se pudo actualizar el estado: ${error}`;
                ordersLoadError.hidden = false;
            } finally {
                stateSelect.disabled = false;
            }
        });
        stateCell.append(stateSelect);

        const totalCell = document.createElement("td");
        const total = document.createElement("strong");
        total.textContent = moneyFormat.format(purchase.Total);
        totalCell.append(total);

        row.append(stateCell, totalCell);
        ordersRows.append(row);
    });

    updateSummary(purchases);
}

async function loadPurchases() {
    ordersLoadError.hidden = true;
    try {
        const purchases = await window.go.services.PurchaseService.GetPurchases();
        renderPurchases(purchases);
    } catch (error) {
        ordersLoadError.textContent = `No se pudieron cargar las compras: ${error}`;
        ordersLoadError.hidden = false;
    }
}

loadPurchases();
