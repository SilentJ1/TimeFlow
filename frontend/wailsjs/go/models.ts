export namespace main {
	
	export class DayStat {
	    date: string;
	    seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new DayStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.seconds = source["seconds"];
	    }
	}
	export class CategoryStat {
	    categoryId: number;
	    categoryName: string;
	    categoryColor: string;
	    seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new CategoryStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.categoryColor = source["categoryColor"];
	        this.seconds = source["seconds"];
	    }
	}
	export class Stats {
	    todaySeconds: number;
	    weekSeconds: number;
	    monthSeconds: number;
	    openTasks: number;
	    dueToday: number;
	    overdue: number;
	    upcoming: number;
	    byCategory: CategoryStat[];
	    recentDays: DayStat[];
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.todaySeconds = source["todaySeconds"];
	        this.weekSeconds = source["weekSeconds"];
	        this.monthSeconds = source["monthSeconds"];
	        this.openTasks = source["openTasks"];
	        this.dueToday = source["dueToday"];
	        this.overdue = source["overdue"];
	        this.upcoming = source["upcoming"];
	        this.byCategory = this.convertValues(source["byCategory"], CategoryStat);
	        this.recentDays = this.convertValues(source["recentDays"], DayStat);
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
	export class TimerState {
	    categoryId: number;
	    categoryName: string;
	    categoryColor: string;
	    title: string;
	    notes: string;
	    startAt: string;
	    accumulatedSeconds: number;
	    elapsedSeconds: number;
	    running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TimerState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.categoryColor = source["categoryColor"];
	        this.title = source["title"];
	        this.notes = source["notes"];
	        this.startAt = source["startAt"];
	        this.accumulatedSeconds = source["accumulatedSeconds"];
	        this.elapsedSeconds = source["elapsedSeconds"];
	        this.running = source["running"];
	    }
	}
	export class TimeEntry {
	    id: number;
	    categoryId: number;
	    categoryName: string;
	    categoryColor: string;
	    title: string;
	    notes: string;
	    startAt: string;
	    endAt: string;
	    durationSeconds: number;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new TimeEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.categoryColor = source["categoryColor"];
	        this.title = source["title"];
	        this.notes = source["notes"];
	        this.startAt = source["startAt"];
	        this.endAt = source["endAt"];
	        this.durationSeconds = source["durationSeconds"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ImportantDate {
	    id: number;
	    title: string;
	    date: string;
	    notes: string;
	    repeatYearly: boolean;
	    categoryId: number;
	    categoryName: string;
	    categoryColor: string;
	    daysUntil: number;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportantDate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.date = source["date"];
	        this.notes = source["notes"];
	        this.repeatYearly = source["repeatYearly"];
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.categoryColor = source["categoryColor"];
	        this.daysUntil = source["daysUntil"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Task {
	    id: number;
	    title: string;
	    notes: string;
	    categoryId: number;
	    categoryName: string;
	    categoryColor: string;
	    priority: number;
	    status: string;
	    dueAt: string;
	    reminderAt: string;
	    createdAt: string;
	    updatedAt: string;
	    completedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.notes = source["notes"];
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.categoryColor = source["categoryColor"];
	        this.priority = source["priority"];
	        this.status = source["status"];
	        this.dueAt = source["dueAt"];
	        this.reminderAt = source["reminderAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.completedAt = source["completedAt"];
	    }
	}
	export class Category {
	    id: number;
	    name: string;
	    color: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.color = source["color"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class BootstrapData {
	    categories: Category[];
	    tasks: Task[];
	    importantDates: ImportantDate[];
	    timeEntries: TimeEntry[];
	    timer?: TimerState;
	    stats?: Stats;
	    dataPath: string;
	
	    static createFrom(source: any = {}) {
	        return new BootstrapData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categories = this.convertValues(source["categories"], Category);
	        this.tasks = this.convertValues(source["tasks"], Task);
	        this.importantDates = this.convertValues(source["importantDates"], ImportantDate);
	        this.timeEntries = this.convertValues(source["timeEntries"], TimeEntry);
	        this.timer = this.convertValues(source["timer"], TimerState);
	        this.stats = this.convertValues(source["stats"], Stats);
	        this.dataPath = source["dataPath"];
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
	
	export class CategoryInput {
	    name: string;
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new CategoryInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.color = source["color"];
	    }
	}
	
	
	
	export class ImportantDateInput {
	    title: string;
	    date: string;
	    notes: string;
	    repeatYearly: boolean;
	    categoryId: number;
	
	    static createFrom(source: any = {}) {
	        return new ImportantDateInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.date = source["date"];
	        this.notes = source["notes"];
	        this.repeatYearly = source["repeatYearly"];
	        this.categoryId = source["categoryId"];
	    }
	}
	
	
	export class TaskInput {
	    title: string;
	    notes: string;
	    categoryId: number;
	    priority: number;
	    dueAt: string;
	    reminderAt: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.notes = source["notes"];
	        this.categoryId = source["categoryId"];
	        this.priority = source["priority"];
	        this.dueAt = source["dueAt"];
	        this.reminderAt = source["reminderAt"];
	    }
	}
	
	export class TimeEntryInput {
	    categoryId: number;
	    title: string;
	    notes: string;
	    startAt: string;
	    endAt: string;
	
	    static createFrom(source: any = {}) {
	        return new TimeEntryInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.title = source["title"];
	        this.notes = source["notes"];
	        this.startAt = source["startAt"];
	        this.endAt = source["endAt"];
	    }
	}
	export class TimerInput {
	    categoryId: number;
	    title: string;
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new TimerInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.title = source["title"];
	        this.notes = source["notes"];
	    }
	}

}

