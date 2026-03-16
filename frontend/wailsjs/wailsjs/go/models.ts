export namespace database {
	
	export class PageResult {
	    total: number;
	    items: any;
	
	    static createFrom(source: any = {}) {
	        return new PageResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.items = source["items"];
	    }
	}
	export class Snippet {
	    id: number;
	    title: string;
	    category: string;
	    language: string;
	    code: string;
	    description: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Snippet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.language = source["language"];
	        this.code = source["code"];
	        this.description = source["description"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}

}

export namespace main {
	
	export class CardGenRequest {
	    bin: string;
	    count: number;
	    expiry: string;
	    cvv: string;
	
	    static createFrom(source: any = {}) {
	        return new CardGenRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bin = source["bin"];
	        this.count = source["count"];
	        this.expiry = source["expiry"];
	        this.cvv = source["cvv"];
	    }
	}
	export class DataQuery {
	    search: string;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new DataQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.search = source["search"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}

}

export namespace script {
	
	export class RunConfig {
	    scriptId: number;
	    concurrency: number;
	    intervalMs: number;
	    timeoutSec: number;
	    cards: string;
	    useProxy: boolean;
	    debugMode: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RunConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scriptId = source["scriptId"];
	        this.concurrency = source["concurrency"];
	        this.intervalMs = source["intervalMs"];
	        this.timeoutSec = source["timeoutSec"];
	        this.cards = source["cards"];
	        this.useProxy = source["useProxy"];
	        this.debugMode = source["debugMode"];
	    }
	}
	export class RunStatus {
	    running: boolean;
	    total: number;
	    completed: number;
	    success: number;
	    failed: number;
	    current: string;
	
	    static createFrom(source: any = {}) {
	        return new RunStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.total = source["total"];
	        this.completed = source["completed"];
	        this.success = source["success"];
	        this.failed = source["failed"];
	        this.current = source["current"];
	    }
	}
	export class Step {
	    action: string;
	    selector: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.selector = source["selector"];
	        this.value = source["value"];
	    }
	}
	export class Script {
	    id: number;
	    name: string;
	    siteUrl: string;
	    steps: Step[];
	    // Go type: time
	    createdAt?: any;
	    // Go type: time
	    updatedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new Script(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.siteUrl = source["siteUrl"];
	        this.steps = this.convertValues(source["steps"], Step);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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

export namespace tools {
	
	export class Address {
	    firstName: string;
	    lastName: string;
	    street: string;
	    city: string;
	    state: string;
	    zip: string;
	    phone: string;
	    email: string;
	    birthdate: string;
	    gender: string;
	
	    static createFrom(source: any = {}) {
	        return new Address(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.firstName = source["firstName"];
	        this.lastName = source["lastName"];
	        this.street = source["street"];
	        this.city = source["city"];
	        this.state = source["state"];
	        this.zip = source["zip"];
	        this.phone = source["phone"];
	        this.email = source["email"];
	        this.birthdate = source["birthdate"];
	        this.gender = source["gender"];
	    }
	}
	export class BINInfo {
	    bin: string;
	    brand: string;
	    type: string;
	    level: string;
	    bank: string;
	    country: string;
	    countryCode: string;
	
	    static createFrom(source: any = {}) {
	        return new BINInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bin = source["bin"];
	        this.brand = source["brand"];
	        this.type = source["type"];
	        this.level = source["level"];
	        this.bank = source["bank"];
	        this.country = source["country"];
	        this.countryCode = source["countryCode"];
	    }
	}
	export class GeneratedCard {
	    number: string;
	    expiry: string;
	    cvv: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratedCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.number = source["number"];
	        this.expiry = source["expiry"];
	        this.cvv = source["cvv"];
	    }
	}
	export class TempMailMessage {
	    id: string;
	    from: string;
	    subject: string;
	    date: string;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new TempMailMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.from = source["from"];
	        this.subject = source["subject"];
	        this.date = source["date"];
	        this.body = source["body"];
	    }
	}
	export class TempMailbox {
	    name: string;
	    address: string;
	
	    static createFrom(source: any = {}) {
	        return new TempMailbox(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	    }
	}

}

