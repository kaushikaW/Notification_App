package com.kau.authService.auth.service.impl;

import com.kau.authService.auth.dto.request.LoginRequest;
import com.kau.authService.auth.dto.request.RegisterRequest;
import com.kau.authService.auth.dto.response.JwtResponse;
import com.kau.authService.auth.dto.response.MessageResponse;
import com.kau.authService.auth.entity.Role;
import com.kau.authService.auth.entity.RoleName;
import com.kau.authService.auth.entity.User;
import com.kau.authService.auth.repository.RoleRepository;
import com.kau.authService.auth.repository.UserRepository;
import com.kau.authService.auth.security.jwt.JwtService;
import com.kau.authService.auth.security.service.CustomUserDetails;
import com.kau.authService.auth.service.AuthService;
import com.kau.authService.exception.BadRequestException;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.Authentication;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;

import java.util.Set;

@Service
public class AuthServiceImpl implements AuthService {

        @Autowired
        private AuthenticationManager authenticationManager;

        @Autowired
        private UserRepository userRepository;

        @Autowired
        private RoleRepository roleRepository;

        @Autowired
        private PasswordEncoder passwordEncoder;

        @Autowired
        private JwtService jwtService;

        @Override
        public JwtResponse login(LoginRequest request) {

                Authentication authentication = authenticationManager.authenticate(
                                new UsernamePasswordAuthenticationToken(
                                                request.getUsername(),
                                                request.getPassword()));

                CustomUserDetails user = (CustomUserDetails) authentication.getPrincipal();

                String token = jwtService.generateToken(user);

                return JwtResponse.builder()
                                .token(token)
                                .username(user.getUsername())
                                .build();
        }

        @Override
        public MessageResponse register(RegisterRequest request) {

                if (userRepository.existsByUsername(request.getUsername())) {
                        throw new BadRequestException("Username already exists");
                }

                if (userRepository.existsByEmail(request.getEmail())) {
                        throw new BadRequestException("Email already exists");
                }

                // Get default role
                Role userRole = roleRepository.findByName(RoleName.ROLE_USER)
                                .orElseThrow(() -> new RuntimeException("Default role not found"));

                // 👤 Create user with role
                User user = User.builder()
                                .username(request.getUsername())
                                .email(request.getEmail())
                                .password(passwordEncoder.encode(request.getPassword()))
                                .enabled(true)
                                .roles(Set.of(userRole)) // ⭐ IMPORTANT FIX
                                .build();

                userRepository.save(user);

                return new MessageResponse("User registered successfully");
        }
}