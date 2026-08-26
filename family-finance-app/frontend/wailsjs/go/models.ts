export namespace main {
	
	export class Transaction {
	    id: number;
	    userName: string;
	    categoryName: string;
	    amount: number;
	    description: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Transaction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userName = source["userName"];
	        this.categoryName = source["categoryName"];
	        this.amount = source["amount"];
	        this.description = source["description"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class UserStat {
	    income: number;
	    expense: number;
	    expensePct: number;
	
	    static createFrom(source: any = {}) {
	        return new UserStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.income = source["income"];
	        this.expense = source["expense"];
	        this.expensePct = source["expensePct"];
	    }
	}
	export class DashboardData {
	    totalIncome: number;
	    totalExpense: number;
	    netBalance: number;
	    savingsRate: number;
	    userStats: Record<string, UserStat>;
	    transactions: Transaction[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalIncome = source["totalIncome"];
	        this.totalExpense = source["totalExpense"];
	        this.netBalance = source["netBalance"];
	        this.savingsRate = source["savingsRate"];
	        this.userStats = this.convertValues(source["userStats"], UserStat, true);
	        this.transactions = this.convertValues(source["transactions"], Transaction);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

