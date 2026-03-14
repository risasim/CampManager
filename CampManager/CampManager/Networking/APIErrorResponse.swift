//
//  APIErrorResponse.swift
//  CampManager
//
//  Created by Richard Šimoník on 14.03.2026.
//
import Foundation

// MARK: - API Error Response Model
struct APIErrorResponse: nonisolated Codable {
    let name: String?
    let msg: String?
    let details: String?
    let detail: DetailType?
}

enum DetailType: Codable {
    case array([APIErrorDetailResponse])
    case string(String)

    init(from decoder: Decoder) throws {
        let container = try decoder.singleValueContainer()

        if let array = try? container.decode([APIErrorDetailResponse].self) {
            self = .array(array)
        } else if let string = try? container.decode(String.self) {
            self = .string(string)
        } else {
            throw DecodingError.typeMismatch(
                DetailType.self,
                DecodingError.Context(codingPath: decoder.codingPath, debugDescription: "Detail must be either a String or an Array")
            )
        }
    }

    func encode(to encoder: Encoder) throws {
        var container = encoder.singleValueContainer()
        switch self {
        case .array(let array):
            try container.encode(array)
        case .string(let string):
            try container.encode(string)
        }
    }
}

struct APIErrorDetailResponse: Codable {
    let msg: String?
    let loc: [String]?
    
    var formattedMessage: String {
        guard let msg = msg else { return "" }
        return (loc.map({ " (\($0)) " }) ?? "") + msg
    }
}

// MARK: - Enhanced APIError Enum
enum APIError: Error, LocalizedError {
    case invalidRequest
    case invalidResponse
    case networkError(Error)
    case httpError(statusCode: Int, data: Data)
    case decodingError(Error)
    case unauthorized
    case forbidden
    case notFound
    case serverError
    case serverErrorWithMessage(APIErrorResponse) // New case for structured server errors
    case unknown
    
    var errorDescription: String? {
        switch self {
        case .invalidRequest:
            return "Invalid request"
        case .invalidResponse:
            return "Invalid response"
        case .networkError(let error):
            return "Network error: \(error.localizedDescription)"
        case .httpError(let statusCode, _):
            return "HTTP Error: \(statusCode)"
        case .decodingError(let error):
            return "Decoding error: \(error.localizedDescription)"
        case .unauthorized:
            return "Unauthorized access"
        case .forbidden:
            return "Access forbidden"
        case .notFound:
            return "Resource not found"
        case .serverError:
            return "Server error"
        case .serverErrorWithMessage(let errorResponse):
            if let detail = errorResponse.detail {
                switch detail {
                case .array(let items):
                    return errorResponse.msg == nil ? (items.first?.formattedMessage ?? "") : errorResponse.msg
                case .string(let message):
                    return errorResponse.msg == nil ? message : errorResponse.msg
                }
            } else {
                return "Unknown error"
            }
        case .unknown:
            return "Unknown error"
        }
    }
    
    // Check if this is an authentication error
    var isAuthenticationError: Bool {
        switch self {
        case .unauthorized:
            return true
        case .serverErrorWithMessage(let errorResponse):
            return errorResponse.name == "NOT_AUTHORIZED_ERROR"
        default:
            return false
        }
    }
    
    // Static function to map HTTP status codes to APIError
    static func mapError(statusCode: Int, data: Data) -> APIError {
        switch statusCode {
        case 401:
            return .unauthorized
        case 403:
            return .forbidden
        case 404:
            return .notFound
        case 500...599:
            return .serverError
        default:
            return .httpError(statusCode: statusCode, data: data)
        }
    }
    
    // New function to handle error response with JSON decoding
    static func handleErrorResponse(statusCode: Int, data: Data, decoder: JSONDecoder = JSONDecoder()) -> APIError {
        // Try to decode as structured error response first
        do {
            let errorResponse = try decoder.decode(APIErrorResponse.self, from: data)
            return .serverErrorWithMessage(errorResponse)
        } catch {
            // If decoding fails, fall back to generic status code mapping
            print("Failed to decode error response as APIErrorResponse: \(error)")
            return mapError(statusCode: statusCode, data: data)
        }
    }
}
