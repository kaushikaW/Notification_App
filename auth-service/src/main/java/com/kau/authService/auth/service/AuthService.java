package com.kau.authService.auth.service;


import com.kau.authService.auth.dto.request.LoginRequest;
import com.kau.authService.auth.dto.request.RegisterRequest;
import com.kau.authService.auth.dto.response.JwtResponse;
import com.kau.authService.auth.dto.response.MessageResponse;

public interface AuthService {

    JwtResponse login(LoginRequest request);

    MessageResponse register(RegisterRequest request);
}