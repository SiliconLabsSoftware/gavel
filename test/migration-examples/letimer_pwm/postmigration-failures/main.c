/***************************************************************************//**
 * @file main.c
 * @brief LETIMER pulse width modulation
 *******************************************************************************
 * # License
 * <b>Copyright 2021 Silicon Laboratories Inc. www.silabs.com</b>
 ******************************************************************************/

#include "em_device.h"
#include "sl_hal_system_generic.h"
#include "sl_clock_manager.h"
#include "sl_device_peripheral.h"
#include "em_cmu.h"
#include "sl_hal_gpio.h"
#include "sl_hal_letimer.h"
#include "bsp.h"

#define OUT_FREQ 1
#define DUTY_CYCLE 30

#define LET0OUT0PORT	SL_GPIO_PORT_A
#define LET0OUT0PIN		0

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
  else {
    sl_hal_gpio_set_pin_mode(&pb0, SL_GPIO_MODE_DISABLED, false);
    sl_clock_manager_disable_bus_clock(SL_BUS_CLOCK_GPIO);
  }
}

void initGpio(void)
{
  sl_gpio_t let_out = { .port = LET0OUT0PORT, .pin = LET0OUT0PIN };
  sl_hal_gpio_set_pin_mode(&let_out, SL_GPIO_MODE_PUSH_PULL, true);
}

void initCmu(void)
{
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_GPIO);
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_LETIMER0);
}

void initClock(void)
{
  CMU_LFXOInit_TypeDef lfxoInit = CMU_LFXOINIT_DEFAULT;
  CMU_LFXOInit(&lfxoInit);

  CMU_ClockSelectSet(cmuClock_EM23GRPACLK, cmuSelect_LFXO);
}

void initLetimer(void)
{
  sl_hal_letimer_init_t letimerInit = SL_HAL_LETIMER_INIT_DEFAULT;

  uint32_t topValue = CMU_ClockFreqGet(cmuClock_LETIMER0) / OUT_FREQ;

  letimerInit.comp0Top = true;
  letimerInit.topValue = topValue;
  letimerInit.ufoa0 = letimerUFOAPwm;
  letimerInit.repMode = letimerRepeatFree;

  GPIO->LETIMERROUTE.ROUTEEN = GPIO_LETIMER_ROUTEEN_OUT0PEN;
  GPIO->LETIMERROUTE.OUT0ROUTE = \
      (LET0OUT0PORT << _GPIO_LETIMER_OUT0ROUTE_PORT_SHIFT) \
      | (LET0OUT0PIN << _GPIO_LETIMER_OUT0ROUTE_PIN_SHIFT);

  sl_hal_letimer_set_compare(LETIMER0, 0, topValue * DUTY_CYCLE / 100);

  sl_hal_letimer_init(LETIMER0, &letimerInit);
}

int main(void)
{
  sl_hal_system_init();

  escapeHatch();

  EMU->CTRL_SET = EMU_CTRL_EM2DBGEN;

  initCmu();
  initClock();
  initGpio();
  initLetimer();

  while (1)
  {
    EMU_EnterEM2(true);
  }
}
