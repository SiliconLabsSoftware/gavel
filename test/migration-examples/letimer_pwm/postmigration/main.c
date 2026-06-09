/***************************************************************************//**
 * @file main.c
 * @brief This project demonstrates pulse width modulation using the LETIMER
 * module. Expansion Header Pin 5 is configured for PWM output.
 *******************************************************************************
 * # License
 * <b>Copyright 2021 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: Zlib
 *
 * The licensor of this software is Silicon Laboratories Inc.
 *
 * This software is provided 'as-is', without any express or implied
 * warranty. In no event will the authors be held liable for any damages
 * arising from the use of this software.
 *
 * Permission is granted to anyone to use this software for any purpose,
 * including commercial applications, and to alter it and redistribute it
 * freely, subject to the following restrictions:
 *
 * 1. The origin of this software must not be misrepresented; you must not
 *    claim that you wrote the original software. If you use this software
 *    in a product, an acknowledgment in the product documentation would be
 *    appreciated but is not required.
 * 2. Altered source versions must be plainly marked as such, and must not be
 *    misrepresented as being the original software.
 * 3. This notice may not be removed or altered from any source distribution.
 *
 *******************************************************************************
 * # Evaluation Quality
 * This code has been minimally tested to ensure that it builds and is suitable 
 * as a demonstration for evaluation purposes only. This code will be maintained
 * at the sole discretion of Silicon Labs.
 ******************************************************************************/

#include "em_device.h"
#include "sl_hal_system_generic.h"
#include "sl_clock_manager.h"
#include "sl_device_peripheral.h"
#include "sl_hal_emu.h"
#include "sl_hal_gpio.h"
#include "sl_hal_letimer.h"
#include "sl_power_manager.h"
#include "bsp.h"

// Desired frequency in Hz
#define OUT_FREQ 1

// Duty cycle percentage
#define DUTY_CYCLE 30

// LET0_O0 port/pin defs (Only ports A and B are available for LET0_O0 output)
// PA0 = (Expansion Header 5 (4263B/C, 4186A), Expansion Header 11 (4263A))
#define LET0OUT0PORT	SL_GPIO_PORT_A
#define LET0OUT0PIN		0

/**************************************************************************//**
 * @brief escapeHatch()
 * When developing or debugging code that enters EM2 or
 * lower, it's a good idea to have an "escape hatch" type
 * mechanism, e.g. a way to pause the device so that a debugger can
 * connect in order to erase flash, among other things.
 *
 * Before proceeding with this example, make sure PB0 is not pressed.
 * If the PB0 pin is low, turn on LED0 and execute the breakpoint
 * instruction to stop the processor in EM0 and allow a debug
 * connection to be made.
 *****************************************************************************/
void escapeHatch(void)
{
  sl_gpio_t pb0 = { .port = BSP_GPIO_PB0_PORT, .pin = BSP_GPIO_PB0_PIN };

  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_GPIO);
  sl_hal_gpio_set_pin_mode(&pb0, SL_GPIO_MODE_INPUT_PULL_FILTER, true);
  if (sl_hal_gpio_get_pin_input(&pb0) == 0) {
    sl_gpio_t led0 = { .port = BSP_GPIO_LED0_PORT, .pin = BSP_GPIO_LED0_PIN };
    sl_hal_gpio_set_pin_mode(&led0, SL_GPIO_MODE_PUSH_PULL, true);
    __BKPT(0);
  }
  // Pin not asserted, so disable input
  else {
    sl_hal_gpio_set_pin_mode(&pb0, SL_GPIO_MODE_DISABLED, false);
    sl_clock_manager_disable_bus_clock(SL_BUS_CLOCK_GPIO);
  }
}

/**************************************************************************//**
 * @brief GPIO initialization
 *****************************************************************************/
void initGpio(void)
{
  // Configure LET0_O0 output
  sl_gpio_t let_out = { .port = LET0OUT0PORT, .pin = LET0OUT0PIN };
  sl_hal_gpio_set_pin_mode(&let_out, SL_GPIO_MODE_PUSH_PULL, true);
}

/**************************************************************************//**
 * @brief
 *    CMU initialization
 *****************************************************************************/
void initCmu(void)
{
  // Enable clock to GPIO and LETIMER0
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_GPIO);
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_LETIMER0);
}

/**************************************************************************//**
 * @brief Clock initialization
 *****************************************************************************/
void initClock(void)
{
  // LFXO initialization is handled by the Clock Manager during the sl_main
  // initialization sequence. Configure LFXO in sl_clock_manager_oscillator_config.h
  //CMU_LFXOInit_TypeDef lfxoInit = CMU_LFXOINIT_DEFAULT;
  //CMU_LFXOInit(&lfxoInit);

  // Select LFXO for the LETIMER - configure in sl_clock_manager_tree_config.h
  //CMU_ClockSelectSet(cmuClock_EM23GRPACLK, cmuSelect_LFXO);
}

/**************************************************************************//**
 * @brief LETIMER initialization
 *****************************************************************************/
void initLetimer(void)
{
  sl_hal_letimer_init_t letimerInit = SL_HAL_LETIMER_INIT_DEFAULT;

  // Calculate the top value (frequency) based on clock source
  sl_clock_branch_t clock_branch = sl_device_peripheral_get_clock_branch(SL_PERIPHERAL_LETIMER0);
  uint32_t letimerFreq;
  sl_clock_manager_get_clock_branch_frequency(clock_branch, &letimerFreq);
  uint32_t topValue = letimerFreq / OUT_FREQ;

  // Reload top on underflow, PWM output, and run in free mode
  letimerInit.enable_top = true;
  letimerInit.underflow_output0_action = SL_HAL_LETIMER_UNDERFLOW_OUTPUT_ACTION_PWM;
  letimerInit.repeat_mode = SL_HAL_LETIMER_REPEAT_MODE_FREE;
  // topValue field removed in HAL; top is set via sl_hal_letimer_set_top() below

  // Enable LETIMER0 output0 on PA6
  GPIO->LETIMERROUTE.ROUTEEN = GPIO_LETIMER_ROUTEEN_OUT0PEN;
  GPIO->LETIMERROUTE.OUT0ROUTE = \
      (LET0OUT0PORT << _GPIO_LETIMER_OUT0ROUTE_PORT_SHIFT) \
      | (LET0OUT0PIN << _GPIO_LETIMER_OUT0ROUTE_PIN_SHIFT);

  // Initialize LETIMER (init no longer starts the timer in HAL)
  sl_hal_letimer_init(LETIMER0, &letimerInit);
  sl_hal_letimer_enable(LETIMER0);

  // Set the top value (frequency)
  sl_hal_letimer_set_top(LETIMER0, topValue);

  // Set COMP0 to control duty cycle
  sl_hal_letimer_set_compare(LETIMER0, 0, topValue * DUTY_CYCLE / 100);

  // Start the timer
  sl_hal_letimer_start(LETIMER0);
}

/**************************************************************************//**
 * @brief  Main function
 *****************************************************************************/
int main(void)
{
  // Chip errata
  sl_hal_system_init();

  // Recommended recovery procedure for code in development
  escapeHatch();

  /* Note: On EFR32xG22 devices and later, the DEBUG block on the device is 
     powered off by default in low power modes EM2 and below.  Setting the 
     EM2DBGEN bit in EMU_CTRL will cause the device to keep DEBUG powered on in
     EM2.  Because DEBUG and LETIMER are on different power sub-domains on xG23
     and this example goes into EM2 in a while(1) loop, this is necessary in
     order to reconnect the debugger for subsequent device erase and
     programming.  When the EM2DBGEN bit is set, the device will exhibit
     slightly higher EM2 current consumption than when EM2DBGEN is not set. */
  EMU->CTRL_SET = EMU_CTRL_EM2DBGEN;

  // Initializations
  initCmu();
  initClock();
  initGpio();
  initLetimer();

  // Enter low energy state, PWM will continue
  while (1)
  {
    // EMU_EnterEM2 is deprecated - use the power manager to enter low power
    sl_power_manager_sleep();
  }
}
