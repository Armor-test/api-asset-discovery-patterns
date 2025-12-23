/**
 * Spring Boot Controller - Analytics Domain
 * Demonstrates Spring Boot path concatenation and all annotation patterns
 */

package com.example.analytics;

import org.springframework.web.bind.annotation.*;

// Class-level base path - concatenates with method paths
@RestController
@RequestMapping("/analytics")
public class AnalyticsController {

    // Pattern 1: @GetMapping concatenation
    // Result: /analytics/users
    @GetMapping("/users")
    public Object getUsers() {
        return new Object();
    }

    // Pattern 2: @PostMapping concatenation
    // Result: /analytics/users
    @PostMapping("/users")
    public Object createUser() {
        return new Object();
    }

    // Pattern 3: Path parameter with concatenation
    // Result: /analytics/users/{id}
    @GetMapping("/users/{id}")
    public Object getUser(@PathVariable String id) {
        return new Object();
    }

    // Pattern 4: @PutMapping
    // Result: /analytics/users/{id}
    @PutMapping("/users/{id}")
    public Object updateUser(@PathVariable String id) {
        return new Object();
    }

    // Pattern 5: @DeleteMapping
    // Result: /analytics/users/{id}
    @DeleteMapping("/users/{id}")
    public Object deleteUser(@PathVariable String id) {
        return new Object();
    }

    // Pattern 6: @PatchMapping
    // Result: /analytics/users/{id}
    @PatchMapping("/users/{id}")
    public Object patchUser(@PathVariable String id) {
        return new Object();
    }

    // Pattern 7: Empty method path - uses base only
    // Result: /analytics
    @GetMapping("")
    public Object getAnalytics() {
        return new Object();
    }

    // Pattern 8: value= attribute instead of default
    // Result: /analytics/reports
    @GetMapping(value = "/reports")
    public Object getReports() {
        return new Object();
    }
}

// Controller without class-level path
@RestController
class RootController {

    // Pattern 9: No base path, just method path
    // Result: /analytics/health
    @GetMapping("/analytics/health")
    public Object health() {
        return new Object();
    }
}
