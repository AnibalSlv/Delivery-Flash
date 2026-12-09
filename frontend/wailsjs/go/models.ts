export namespace services {
	
	export class DashboardStats {
	    ProductCount: number;
	    StockUnits: number;
	    InventoryValue: number;
	    CustomerCount: number;
	    PurchaseCount: number;
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ProductCount = source["ProductCount"];
	        this.StockUnits = source["StockUnits"];
	        this.InventoryValue = source["InventoryValue"];
	        this.CustomerCount = source["CustomerCount"];
	        this.PurchaseCount = source["PurchaseCount"];
	    }
	}
	export class Product {
	    ID: number;
	    Name: string;
	    Category: string;
	    Amount: number;
	    Total: number;
	
	    static createFrom(source: any = {}) {
	        return new Product(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Category = source["Category"];
	        this.Amount = source["Amount"];
	        this.Total = source["Total"];
	    }
	}
	export class Purchase {
	    ProductID: number;
	    UserID: number;
	    ProductName: string;
	    UserName: string;
	    Email: string;
	    State: string;
	    Total: number;
	
	    static createFrom(source: any = {}) {
	        return new Purchase(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ProductID = source["ProductID"];
	        this.UserID = source["UserID"];
	        this.ProductName = source["ProductName"];
	        this.UserName = source["UserName"];
	        this.Email = source["Email"];
	        this.State = source["State"];
	        this.Total = source["Total"];
	    }
	}
	export class PurchaseItem {
	    ProductID: number;
	    Quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new PurchaseItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ProductID = source["ProductID"];
	        this.Quantity = source["Quantity"];
	    }
	}
	export class TopProduct {
	    Name: string;
	    Price: number;
	
	    static createFrom(source: any = {}) {
	        return new TopProduct(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Price = source["Price"];
	    }
	}
	export class User {
	    ID: number;
	    Name: string;
	    Email: string;
	    Telephone: string;
	    Direction: string;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Email = source["Email"];
	        this.Telephone = source["Telephone"];
	        this.Direction = source["Direction"];
	    }
	}

}

