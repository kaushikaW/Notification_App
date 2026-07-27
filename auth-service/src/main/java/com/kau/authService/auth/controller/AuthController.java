package com.kau.authService.auth.controller;

import com.kau.authService.auth.dto.request.LoginRequest;
import com.kau.authService.auth.dto.request.RegisterRequest;
import com.kau.authService.auth.dto.response.JwtResponse;
import com.kau.authService.auth.dto.response.MessageResponse;
import com.kau.authService.auth.dto.response.UserSummaryResponse;
import com.kau.authService.auth.service.AuthService;
import com.kau.authService.auth.service.UserService;
import com.kau.authService.common.response.ApiResponse;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/auth")
public class AuthController {

    @Autowired
    private AuthService authService;

    @Autowired  
    private UserService userService;

    @PostMapping("/login")
    public ResponseEntity<ApiResponse<JwtResponse>> login(@RequestBody LoginRequest request) {

        JwtResponse jwt = authService.login(request);

        return ResponseEntity.ok(
                ApiResponse.<JwtResponse>builder()
                        .success(true)
                        .status(200)
                        .message("Login successful")
                        .data(jwt)
                        .build()
        );
    }

    @PostMapping("/register")
    public ResponseEntity<ApiResponse<MessageResponse>> register(@RequestBody RegisterRequest request) {

        MessageResponse result = authService.register(request);

        return ResponseEntity.status(201).body(
                ApiResponse.<MessageResponse>builder()
                        .success(true)
                        .status(201)
                        .message("User registered successfully")
                        .data(result)
                        .build()
        );
    }


      @GetMapping("/users/{id}")
    public ResponseEntity<ApiResponse<UserSummaryResponse>> getUserById(@PathVariable Long id) {

         return userService.getUserById(id)
                .map(user -> ResponseEntity.ok(
                        ApiResponse.<UserSummaryResponse>builder()
                                .success(true)
                                .status(200)
                                .message("User found")
                                .data(user)
                                .build()
                ))
                .orElse(
                        ResponseEntity.status(404).body(
                                ApiResponse.<UserSummaryResponse>builder()
                                        .success(false)
                                        .status(404)
                                        .message("User not found")
                                        .data(null)
                                        .build()
                        )
                );
    }
    }
    
    

