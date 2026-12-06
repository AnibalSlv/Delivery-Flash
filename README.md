# Ecco-Flash

Ecco-Flash es una aplicación de escritorio para consultar un catálogo de productos y gestionar el inventario y las compras de una tienda. Está construida con Go y Wails, usa HTML, CSS y JavaScript en la interfaz, y persiste sus datos en SQLite.

## Funcionalidades

### Tienda

- Consulta los productos del catálogo, con su precio y existencias.
- Busca productos por nombre.
- Agrega productos al carrito, cambia cantidades sin superar el stock disponible o los quita.
- Registra una compra con nombre, correo, teléfono y dirección de entrega.
- Al confirmar la compra, registra o actualiza los datos del cliente y descuenta las unidades adquiridas del inventario.

### Administración

- **Dashboard:** muestra el valor estimado del inventario, el número de productos, clientes y registros de compra, además de gráficos y clientes recientes.
- **Inventario:** permite crear, editar, buscar, filtrar y eliminar productos. Los filtros incluyen categoría y estado de existencias.
- **Pedidos:** muestra los productos comprados y permite cambiar su estado entre Pendiente, Preparando, En camino, Entregado y Cancelado.

El estado de inventario se calcula así: **Agotado** cuando hay 0 unidades, **Stock bajo** cuando hay de 1 a 5 y **En stock** cuando hay más de 5.

## Tecnologías

- Go 1.25 o superior
- Wails v2.17
- SQLite (`go-sqlite3`)
- HTML, CSS y JavaScript sin un framework de frontend
- Chart.js para los gráficos del dashboard

## Requisitos para desarrollo

1. Instala Go 1.25 o superior.
2. Instala las dependencias nativas requeridas por Wails para tu sistema operativo. Consulta la [guía de instalación de Wails](https://wails.io/docs/gettingstarted/installation/).
3. Instala la CLI de Wails en la misma versión usada por el proyecto:

   ```sh
   go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
   ```

   Asegúrate de que el directorio `bin` de tu instalación de Go esté en el `PATH`.

## Ejecutar en modo desarrollo

Desde la raíz del repositorio:

```sh
wails dev
```

Wails compila el backend y sirve la interfaz durante el desarrollo. La interfaz está en `frontend/src`; los archivos de enlace de Wails para el frontend se encuentran en `frontend/wailsjs`.

## Compilar

Desde la raíz del repositorio:

```sh
wails build
```

El resultado de la compilación se coloca en `build/bin`. Para crear una aplicación para otro sistema operativo puede ser necesario compilar desde ese sistema y contar con sus herramientas nativas; consulta la documentación de Wails para los detalles de cada plataforma.

## Estructura del proyecto

```text
.
├── app.go                    # Ciclo de vida y métodos de la aplicación Wails
├── main.go                   # Inicio, configuración y servicios enlazados
├── backend/
│   ├── manager.go            # Inicialización y cierre de servicios
│   ├── database/             # Apertura y preparación de SQLite
│   └── services/             # Productos, clientes y compras
├── frontend/
│   ├── src/
│   │   ├── index.html        # Tienda
│   │   ├── customer-home.js  # Catálogo, carrito y checkout
│   │   └── modules/
│   │       ├── dashboard/    # Dashboard
│   │       ├── inventory/    # Inventario
│   │       └── orders/       # Compras y estados
│   └── wailsjs/              # Enlaces generados para llamar al backend
└── build/                    # Recursos y salida de compilación
```

## Datos y modelo de compras

La aplicación abre la base SQLite en `backend/database/eccoflash_db`, una ruta relativa al directorio desde el que se inicia. Al abrirla, prepara las tablas necesarias y mantiene allí los productos, clientes y registros de compra. Haz una copia de seguridad de esa base antes de reemplazarla o modificar datos manualmente.

Una compra se registra por producto y cliente, no como una orden agrupada con folio independiente. Por eso, la tabla de Pedidos muestra cada producto comprado por un cliente. El importe mostrado corresponde al precio guardado para ese producto; no representa un total de orden con envío. La aplicación no implementa cobros ni cálculo del costo de envío.

Los datos de contacto ingresados durante la compra se guardan en la base local. El proyecto no implementa inicio de sesión ni permisos diferenciados para el área administrativa; protege el acceso al equipo y a los archivos de datos según las necesidades de tu instalación.

## Verificaciones

Para ejecutar las pruebas Go:

```sh
go test ./...
```

## Estado y alcance

El flujo implementado cubre el catálogo, carrito, registro de compras, inventario, dashboard y actualización de estados de compra. La interfaz también contiene enlaces o referencias visuales a elementos como Favoritos y Shop que no corresponden a flujos funcionales implementados. Verifica el alcance del código antes de presentarlos como funciones disponibles.
