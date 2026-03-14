//
//  APIEndpointProtocol.swift
//  CampManager
//
//  Created by Richard Šimoník on 14.03.2026.
//

import Foundation

protocol Endpoint {
    var baseURL: URL { get }
    var path: String { get }
    var method: HTTPMethod { get }
    var headers: [String: String]? { get }
    var parameters: [String: Any]? { get }
    var queryItems: [URLQueryItem]? { get }
    var body: Data? { get }
    var urlRequest: URLRequest? { get }
}



extension Endpoint {
    // Default implementation
    var headers: [String: String]? {
        return ["Content-Type": "application/json"]
    }
    
    var parameters: [String: Any]? {
        return nil
    }
    
    var queryItems: [URLQueryItem]? {
        return nil
    }
    
    var body: Data? {
        if let parameters = parameters {
            return try? JSONSerialization.data(withJSONObject: parameters)
        }
        return nil
    }
    
    var urlRequest: URLRequest? {
        var components = URLComponents(url: baseURL.appendingPathComponent(path), resolvingAgainstBaseURL: true)
        
        if let queryItems = queryItems, !queryItems.isEmpty {
            components?.queryItems = queryItems
        }
        
        guard let url = components?.url else { return nil }
        
        
        var request = URLRequest(url: url)
        request.httpMethod = method.rawValue
        
        // Add headers
        if let headers = headers {
            for (key, value) in headers {
                request.addValue(value, forHTTPHeaderField: key)
            }
        }
        
        // Add body if there's data
        if let body = body {
            request.httpBody = body
        }
        
        
        return request
    }
}

enum HTTPMethod: String {
    case get = "GET"
    case post = "POST"
    case put = "PUT"
    case patch = "PATCH"
    case delete = "DELETE"
}
