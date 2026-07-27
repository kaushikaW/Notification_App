package com.kau.authService.auth.controller;

import com.kau.authService.auth.dto.request.CreateAdminRequest;
import com.kau.authService.auth.dto.response.MessageResponse;
import com.kau.authService.auth.service.UserService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/admin/users")
public class AdminUserController {

    @Autowired
    private UserService userService;

    @PostMapping("/create-admin")
    @PreAuthorize("hasRole('ADMIN')")
    public ResponseEntity<MessageResponse> createAdmin(
            @RequestBody CreateAdminRequest request) {

        MessageResponse response = userService.createAdmin(request);

        return ResponseEntity.ok(response);
    }

    

    
}