export interface PackSizesResponse {
    sizes: number[];
}

export interface CalculateRequest {
    order: number;
}

export interface PackCount {
    size: number;
    count: number;
}

export interface CalculateResponse {
    packs: PackCount[];
    totalItems: number;
    totalPacks: number;
}

export interface ApiError {
    error: string;
}